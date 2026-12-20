import { expect, test } from "@playwright/test";
import { clearE2ERateLimits } from "./db";
import { ACCOUNTS, createClub, deleteE2EClubs, signedInContext } from "./helpers";
import { pngBetween5And10MB, pngJustOver10MB, pngOver10MB } from "./noisy-image";

// Every image upload takes files up to 10 MB (task 071, [C #71], F2 AC5,
// US-6.1 AC1.2). The generated PNGs are random noise, so they really are that big.
const TOO_LARGE = "ไฟล์ต้องมีขนาดไม่เกิน 10 MB";

interface Me {
  data: { item: { avatarUrl: string | null } };
}

test.describe("profile picture", () => {
  test("a ~9 MB picture is accepted; one over 10 MB is refused and nothing is saved", async ({
    browser,
  }) => {
    clearE2ERateLimits();
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    await owner.request.delete("/api/profile/avatar");
    const page = await owner.newPage();
    await page.goto("/account/profile");
    await expect(page.getByText("JPG, PNG, WebP ไม่เกิน 10 MB")).toBeVisible();
    const input = page.getByLabel("เลือกรูปโปรไฟล์");

    await input.setInputFiles({
      name: "big.png",
      mimeType: "image/png",
      buffer: pngBetween5And10MB(),
    });
    await expect(page.getByText("อัปโหลดรูปแล้ว")).toBeVisible({ timeout: 30_000 });
    const me = (await (await owner.request.get("/api/auth/me")).json()) as Me;
    expect(me.data.item.avatarUrl).not.toBeNull();
    await page.getByRole("button", { name: "ลบรูป" }).click();
    await expect(page.getByText("ลบรูปแล้ว")).toBeVisible();

    await input.setInputFiles({
      name: "huge.png",
      mimeType: "image/png",
      buffer: pngOver10MB(),
    });
    await expect(page.getByRole("alert")).toContainText(TOO_LARGE);
    const after = (await (await owner.request.get("/api/auth/me")).json()) as Me;
    expect(after.data.item.avatarUrl).toBeNull();

    // The server says the same when the browser check is skipped.
    const res = await owner.request.put("/api/profile/avatar", {
      multipart: { file: { name: "huge.png", mimeType: "image/png", buffer: pngJustOver10MB() } },
    });
    expect(res.status()).toBe(400);
    expect(await res.text()).toContain(TOO_LARGE);
    await owner.close();
  });
});

test.describe("check-in photo", () => {
  test("a ~9 MB photo checks in; one over 10 MB is refused and nothing is saved", async ({
    browser,
  }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const club = await createClub(owner.request);
    const page = await owner.newPage();
    await page.goto(`/clubs/${club.id}`);
    await page.getByRole("button", { name: "✓ Check-in วันนี้" }).first().click();
    const sheet = page.getByRole("dialog", { name: "Check-in วันนี้" });

    // Over 10 MB: refused in the sheet, and no check-in exists.
    await sheet.getByLabel("เพิ่มรูป").setInputFiles({
      name: "huge.png",
      mimeType: "image/png",
      buffer: pngOver10MB(),
    });
    await expect(sheet.getByRole("alert")).toContainText(TOO_LARGE);
    const today = async () => {
      const res = await owner.request.get(`/api/clubs/${club.id}/check-ins/today`);
      return ((await res.json()) as { data: { item: { checkIn: { hasPhoto: boolean } | null } } })
        .data.item.checkIn;
    };
    expect(await today()).toBeNull();
    // The server refuses it too, with the same message.
    const refused = await owner.request.post("/api/files", {
      multipart: {
        purpose: "checkin",
        file: { name: "huge.png", mimeType: "image/png", buffer: pngJustOver10MB() },
      },
    });
    expect(refused.status()).toBe(400);
    expect(await refused.text()).toContain(TOO_LARGE);

    // About 9 MB: uploaded, then checked in with the photo.
    await sheet.getByLabel("เพิ่มรูป").setInputFiles({
      name: "big.png",
      mimeType: "image/png",
      buffer: pngBetween5And10MB(),
    });
    const submit = sheet.getByRole("button", { name: "✓ Check-in" });
    await expect(submit).toBeEnabled({ timeout: 30_000 });
    await submit.click();
    await expect(page.getByText("Check-in สำเร็จ")).toBeVisible();
    expect((await today())?.hasPhoto).toBe(true);

    await deleteE2EClubs(owner.request);
    await owner.close();
  });
});
