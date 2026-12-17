import { expect, test } from "@playwright/test";
import {
  ACCOUNTS,
  createClub,
  deleteE2EClubs,
  E2E_CLUB_NAME,
  joinClub,
  signedInContext,
} from "./helpers";

// E6, US-5.3 AC3: a member has the club page open when the owner deletes the
// club. Within 2 seconds the stream tells them, the club leaves the left menu,
// and ตกลง takes them Home, where the club is gone too (task 049).
test.describe("club deleted while open (E6)", () => {
  test("the member is told within 2 seconds and goes Home", async ({ browser }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);
    const page = await friend.newPage();
    const streamOpen = page.waitForResponse((r) => r.url().endsWith(`/clubs/${club.id}/stream`));
    await page.goto(`/clubs/${club.id}`);
    await streamOpen;
    await expect(page.getByRole("heading", { name: "☀️ วันนี้ของ Club" })).toBeVisible();
    const clubLinks = page.getByRole("link", { name: E2E_CLUB_NAME });
    await expect(clubLinks.first()).toBeVisible();

    // The 2 seconds include the DELETE round trip.
    const startedAt = Date.now();
    await deleteE2EClubs(owner.request);
    const dialog = page.getByRole("dialog", { name: "Club นี้ถูกลบแล้ว" });
    await expect(dialog).toBeVisible({ timeout: 2000 });
    expect(Date.now() - startedAt).toBeLessThan(2000);
    await expect(dialog.getByText("ระบบจะพาคุณกลับหน้าแรก")).toBeVisible();
    await expect(clubLinks).toHaveCount(0);

    await dialog.getByRole("button", { name: "ตกลง" }).click();
    await expect(page).toHaveURL(/\/home$/);
    await expect(dialog).toBeHidden();
    await expect(page.getByText(E2E_CLUB_NAME)).toHaveCount(0);
  });
});
