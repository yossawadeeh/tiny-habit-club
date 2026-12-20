import { expect, test } from "@playwright/test";
import { ACCOUNTS, createClub, deleteE2EClubs, signedInContext } from "./helpers";

// "✓ Check-in วันนี้" in today's box in my calendar (task 066, [C #66], US-6.1
// AC1.3.1): the same sheet as the header button.

/** A date as YYYY-MM-DD in Bangkok (BR-T), `offset` days from today. */
function bangkokDay(offset: number): string {
  const ms = Date.now() + offset * 86_400_000;
  return new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Bangkok" }).format(ms);
}

for (const viewport of [
  { name: "desktop", width: 1280, height: 900 },
  { name: "phone", width: 390, height: 844 },
]) {
  test.describe(`check in today from the calendar (${viewport.name})`, () => {
    test("tap today, check in and see the header chip change", async ({ browser }) => {
      const owner = await signedInContext(browser, ACCOUNTS.owner);
      const club = await createClub(owner.request);
      const page = await owner.newPage();
      await page.setViewportSize({ width: viewport.width, height: viewport.height });
      await page.goto(`/clubs/${club.id}`);
      await expect(page.getByTestId("today-checked-in-count")).toBeVisible();

      const today = page.locator(`button[data-date="${bangkokDay(0)}"]`);
      await expect(today).toHaveAttribute("aria-label", /วันนี้$/u);
      await today.click();
      const box = page.getByRole("group", { name: /รายละเอียด/u });
      await expect(box).toContainText("วันนี้ยังไม่ได้ Check-in");
      await box.getByRole("button", { name: "✓ Check-in วันนี้" }).click();

      const sheet = page.getByRole("dialog", { name: "Check-in วันนี้" });
      await sheet.getByRole("textbox").fill("เช็คอินจากปฏิทิน");
      await sheet.getByRole("button", { name: "✓ Check-in" }).click();

      await expect(page.getByText("Check-in สำเร็จ")).toBeVisible();
      // The header button became the "ทำแล้ว" chip, and the box and sheet are gone.
      await expect(page.getByRole("button", { name: /ทำแล้ว เมื่อ/u })).toBeVisible();
      await expect(page.getByRole("button", { name: "✓ Check-in วันนี้" })).toHaveCount(0);
      await expect(page.getByRole("group", { name: /รายละเอียด/u })).toHaveCount(0);

      // Today's cell now opens the popup with what was said, as before ([C #52]).
      await today.click();
      const popup = page.getByRole("dialog");
      await expect(popup).toContainText("เช็คอินจากปฏิทิน");
      await expect(popup.getByRole("button", { name: "✏️ แก้ข้อความ" })).toBeVisible();

      await deleteE2EClubs(owner.request);
    });
  });
}
