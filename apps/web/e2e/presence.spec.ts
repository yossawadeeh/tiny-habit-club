import { expect, test, type Page } from "@playwright/test";
import { ACCOUNTS, createClub, deleteE2EClubs, joinClub, signedInContext } from "./helpers";

/** How long a closed last tab stays online on the API (events.PresenceGrace). */
const GRACE_MS = 10_000;

/** Opens the club page and waits for its presence snapshot (the online count shows). */
async function openClubPage(page: Page, clubId: string): Promise<void> {
  await page.goto(`/clubs/${clubId}`);
  await expect(page.getByRole("heading", { name: "☀️ วันนี้ของ Club" })).toBeVisible();
  await expect(page.getByTestId("online-count")).toBeVisible();
}

// US-11.1 AC1–AC5, E17, RT-W8, RT-W13 (task 042): A opens the club in two
// tabs and closes one; B still sees A's green dot. Closing the last tab
// turns A offline with a last seen, within 30 seconds (AC3).
test.describe("online presence (F11)", () => {
  test.afterEach(async ({ browser }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    await deleteE2EClubs(owner.request);
    await owner.close();
  });

  test("two tabs are one member: closing one keeps the green dot", async ({ browser }) => {
    test.setTimeout(90_000);
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);

    const b = await owner.newPage();
    await openClubPage(b, club.id);
    const today = b.locator("section", {
      has: b.getByRole("heading", { name: "☀️ วันนี้ของ Club" }),
    });
    const friendOnline = today.getByRole("img", {
      name: `${ACCOUNTS.friend.displayName} (ออนไลน์)`,
    });
    await expect(b.getByTestId("online-count")).toHaveText("🟢 ออนไลน์ 1 คน");
    await expect(friendOnline).toHaveCount(0);

    const tabs = [await friend.newPage(), await friend.newPage()];
    for (const tab of tabs) await openClubPage(tab, club.id);
    await expect(friendOnline).toBeVisible({ timeout: 2000 });
    await expect(b.getByTestId("online-count")).toHaveText("🟢 ออนไลน์ 2 คน");

    await tabs[0].close();
    await b.waitForTimeout(GRACE_MS + 2000);
    await expect(friendOnline).toBeVisible();
    await expect(b.getByTestId("online-count")).toHaveText("🟢 ออนไลน์ 2 คน");

    const closedAt = Date.now();
    await tabs[1].close();
    const box = b.locator("section", {
      has: b.getByRole("heading", { name: /^🎯 เป้า/ }),
    });
    await expect(box.getByText("ออนไลน์ล่าสุด เมื่อสักครู่")).toBeVisible({ timeout: 30_000 });
    expect(Date.now() - closedAt).toBeLessThan(30_000);
    await expect(friendOnline).toHaveCount(0);
    await expect(b.getByTestId("online-count")).toHaveText("🟢 ออนไลน์ 1 คน");

    // The last seen was stored: a fresh page shows it too.
    await b.reload();
    await expect(b.getByRole("heading", { name: "☀️ วันนี้ของ Club" })).toBeVisible();
    await expect(box.getByText("ออนไลน์ล่าสุด เมื่อสักครู่")).toBeVisible();
    await friend.close();
  });
});
