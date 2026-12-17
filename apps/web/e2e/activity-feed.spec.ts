import { expect, test, type APIRequestContext } from "@playwright/test";
import {
  ACCOUNTS,
  cancelCheckIn,
  checkIn,
  createClub,
  deleteE2EClubs,
  editCheckIn,
  joinClub,
  signedInContext,
} from "./helpers";
import { feedSnapshot, openClub, type StreamWindow } from "./feed-helpers";

/** How many items the club's feed has, as the API returns them. */
async function countFeedItems(member: APIRequestContext, clubId: string): Promise<number> {
  const res = await member.get(`/api/clubs/${clubId}/activities`);
  expect(res.ok(), await res.text()).toBe(true);
  return ((await res.json()) as { data: { item: { items: unknown[] } } }).data.item.items.length;
}

// The club's activity feed through the SSE stream (task 021, F9).
test.describe("activity feed", () => {
  test("a member sees a friend's check-in in the feed within 2 seconds (US-6.1 AC4)", async ({
    browser,
  }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);
    const page = await friend.newPage();
    const itemFetches = await openClub(page, club.id);
    // The friend's own join is the only item so far (task 022).
    const feed = page.getByRole("list", { name: "รายการ Activity" });
    await expect(feed.locator("[data-activity-id]")).toHaveCount(1);

    await checkIn(owner.request, club, "วิ่งเช้า 3 กม.");
    await expect(feed.getByText("“วิ่งเช้า 3 กม.”")).toBeVisible({ timeout: 2000 });
    await expect(feed).toContainText(ACCOUNTS.owner.displayName);
    expect(itemFetches, "the item came from the stream event").toHaveLength(1);
    await deleteE2EClubs(owner.request);
  });

  // Week 3 checkpoint: drop the connection, things happen meanwhile, come back:
  // the feed has every missed change once, the same as after a refresh (US-9.1 AC5–AC6).
  test("after a dropped connection the feed catches up with no repeats or gaps", async ({
    browser,
  }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const member = await signedInContext(browser, ACCOUNTS.member);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);
    await joinClub(member.request, club);
    const page = await friend.newPage();
    const itemFetches = await openClub(page, club.id);
    await expect(page.getByRole("list", { name: "รายการ Activity" })).toBeVisible();

    // The friend's connection drops, and stays down: reconnecting fails while offline.
    await friend.setOffline(true);
    await page.evaluate(() => {
      (window as StreamWindow).__dropClubStream?.();
    });
    await expect(page.getByText("กำลังเชื่อมต่อใหม่…")).toBeVisible({ timeout: 5000 });

    // Meanwhile: the owner checks in and edits the message; the member checks in and cancels.
    const ownerCI = await checkIn(owner.request, club, "ก่อนแก้");
    await editCheckIn(owner.request, club, ownerCI, "วิ่ง 5 กม. แก้แล้ว");
    const memberCI = await checkIn(member.request, club, "กดผิด");
    const beforeCancel = await countFeedItems(member.request, club.id);
    await cancelCheckIn(member.request, club, memberCI);
    expect(await countFeedItems(member.request, club.id), "the cancel removed an item").toBe(
      beforeCancel - 1,
    );

    // Back online: the stream resumes with Last-Event-ID and replays what was missed.
    await friend.setOffline(false);
    await expect(page.getByText("กำลังเชื่อมต่อใหม่…")).toBeHidden({ timeout: 10_000 });
    const feed = page.getByRole("list", { name: "รายการ Activity" });
    await expect(feed.getByText("“วิ่ง 5 กม. แก้แล้ว”")).toBeVisible({ timeout: 5000 });
    // The two joins and the owner's check-in: the member's cancelled one is gone.
    await expect(feed.locator("[data-activity-id]")).toHaveCount(3);
    await expect(feed.getByText("“กดผิด”")).toHaveCount(0);
    await expect(feed).toContainText("แก้ไขแล้ว");
    expect(
      itemFetches.length,
      "the missed events came from the stream, item by item",
    ).toBeGreaterThan(0);
    const live = await feedSnapshot(page);

    // A refresh shows exactly the same feed.
    await page.reload();
    await expect(page.getByRole("list", { name: "รายการ Activity" })).toBeVisible();
    expect(await feedSnapshot(page)).toEqual(live);
    await deleteE2EClubs(owner.request);
  });
});
