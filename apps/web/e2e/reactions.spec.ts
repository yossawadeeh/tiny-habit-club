import { expect, test, type APIRequestContext, type Locator, type Page } from "@playwright/test";
import {
  ACCOUNTS,
  cancelCheckIn,
  checkIn,
  createClub,
  deleteE2EClubs,
  joinClub,
  signedInContext,
} from "./helpers";
import { feedSnapshot, openClub } from "./feed-helpers";

/** The reactions of check-in `id`, as the API returns them for the signed-in member. */
async function reactionsOf(member: APIRequestContext, clubId: string, itemId: string) {
  const res = await member.get(`/api/clubs/${clubId}/activities/${itemId}`);
  expect(res.ok(), await res.text()).toBe(true);
  return (
    (await res.json()) as { data: { item: { reactions: { emoji: string; count: number }[] } } }
  ).data.item.reactions;
}

const feedOf = (page: Page) => page.getByRole("list", { name: "รายการ Activity" });
const itemWith = (page: Page, text: string): Locator =>
  feedOf(page).locator("[data-activity-id]", { hasText: text });
const chip = (item: Locator, emoji: string, count: number): Locator =>
  item.getByRole("button", { name: new RegExp(`^${emoji} ${String(count)} คน`) });

async function react(page: Page, item: Locator, name: string): Promise<void> {
  await item.getByRole("button", { name: "เพิ่ม Reaction" }).click();
  await page.getByRole("menuitemradio", { name }).click();
}

// Reactions through the SSE stream (task 023, F8, US-8.1 AC7): everyone who has
// the club open sees them within 2 seconds, and a refresh shows the same.
test.describe("reactions", () => {
  test("a reaction reaches the other member within 2 seconds, changes in place, is taken back, and a refresh agrees", async ({
    browser,
  }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);
    await checkIn(friend.request, club, "วิ่งตอนเย็น");
    const ownerPage = await owner.newPage();
    const friendPage = await friend.newPage();
    await openClub(ownerPage, club.id);
    const itemFetches = await openClub(friendPage, club.id);
    const theirs = itemWith(ownerPage, "“วิ่งตอนเย็น”");
    const mine = itemWith(friendPage, "“วิ่งตอนเย็น”");

    // The owner reacts to the friend's check-in with 🔥.
    await react(ownerPage, theirs, "ไฟ");
    await expect(chip(theirs, "🔥", 1)).toHaveAttribute("aria-pressed", "true");
    // The friend sees the count on their check-in and "X กด 🔥 ให้ Check-in ของ Y" in the feed.
    await expect(chip(mine, "🔥", 1)).toBeVisible({ timeout: 2000 });
    await expect(chip(mine, "🔥", 1)).toHaveAttribute("aria-pressed", "false");
    const reactionItem = feedOf(friendPage).locator("[data-activity-id]", {
      hasText: "กด 🔥 ให้ Check-in ของ",
    });
    await expect(reactionItem).toHaveCount(1, { timeout: 2000 });
    await expect(reactionItem).toContainText(ACCOUNTS.owner.displayName);
    await expect(reactionItem).toContainText(`${ACCOUNTS.friend.displayName} (คุณ)`);
    expect(itemFetches.length, "both came from the stream, by id").toBeGreaterThan(0);

    // Hovering the chip says who gave it.
    await chip(mine, "🔥", 1).hover();
    await expect(friendPage.getByRole("tooltip")).toHaveText(`🔥 ${ACCOUNTS.owner.displayName}`);
    await friendPage.mouse.move(0, 0);

    // The friend reacts to their own check-in: the count goes up, no item is added.
    const itemsBefore = await feedOf(ownerPage).locator("[data-activity-id]").count();
    await react(friendPage, mine, "ปรบมือ");
    await expect(chip(theirs, "👏", 1)).toBeVisible({ timeout: 2000 });
    await expect(feedOf(ownerPage).locator("[data-activity-id]")).toHaveCount(itemsBefore);

    // The owner changes 🔥 to 💪: same item, new emoji, on the friend's screen too.
    await react(ownerPage, theirs, "กล้าม");
    await expect(chip(mine, "💪", 1)).toBeVisible({ timeout: 2000 });
    await expect(friendPage.getByRole("button", { name: /^🔥 \d คน/ })).toHaveCount(0);
    await expect(
      feedOf(friendPage).locator("[data-activity-id]", { hasText: "กด 💪 ให้ Check-in ของ" }),
    ).toHaveCount(1);
    await expect(
      feedOf(friendPage).locator("[data-activity-id]", { hasText: "กด 🔥 ให้ Check-in ของ" }),
    ).toHaveCount(0);

    // Both screens equal what a refresh shows.
    const live = await feedSnapshot(friendPage);
    await friendPage.reload();
    await expect(feedOf(friendPage)).toBeVisible();
    await expect.poll(async () => feedSnapshot(friendPage)).toEqual(live);

    // The owner presses their chip again: taken back, the item is gone for the friend.
    await chip(theirs, "💪", 1).click();
    await expect(friendPage.getByRole("button", { name: /^💪 \d คน/ })).toHaveCount(0, {
      timeout: 2000,
    });
    await expect(
      feedOf(friendPage).locator("[data-activity-id]", { hasText: "ให้ Check-in ของ" }),
    ).toHaveCount(0);
    // The friend's own 👏 on their check-in stays.
    await expect(chip(mine, "👏", 1)).toBeVisible();

    await deleteE2EClubs(owner.request);
  });

  test("cancelling a check-in takes its reactions and their items off the other screen (E10)", async ({
    browser,
  }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);
    const friendCheckIn = await checkIn(friend.request, club, "กดผิดแล้ว");
    const ownerPage = await owner.newPage();
    await openClub(ownerPage, club.id);
    const item = itemWith(ownerPage, "“กดผิดแล้ว”");
    await react(ownerPage, item, "หัวใจ");
    await expect(
      feedOf(ownerPage).locator("[data-activity-id]", { hasText: "กด ❤️ ให้ Check-in ของ" }),
    ).toHaveCount(1, { timeout: 2000 });
    const activityId = (await item.getAttribute("data-activity-id")) ?? "";
    expect(await reactionsOf(owner.request, club.id, activityId)).toEqual([
      expect.objectContaining({ emoji: "❤️", count: 1 }),
    ]);

    await cancelCheckIn(friend.request, club, friendCheckIn);
    await expect(item).toHaveCount(0, { timeout: 2000 });
    await expect(
      feedOf(ownerPage).locator("[data-activity-id]", { hasText: "ให้ Check-in ของ" }),
    ).toHaveCount(0);
    await deleteE2EClubs(owner.request);
  });
});
