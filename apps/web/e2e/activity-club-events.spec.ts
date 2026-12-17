import { expect, test } from "@playwright/test";
import { feedSnapshot, openClub } from "./feed-helpers";
import {
  ACCOUNTS,
  E2E_CLUB_NAME,
  changeGoal,
  checkIn,
  createClub,
  deleteE2EClubs,
  editClub,
  joinClub,
  leaveClub,
  signedInContext,
} from "./helpers";

// Member and club events in the feed and the club page, live (task 022, F9).
test.describe("club events in the feed", () => {
  test("a member sees joins, leaves, edits and goal changes live, the same as after a refresh", async ({
    browser,
  }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const member = await signedInContext(browser, ACCOUNTS.member);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);
    const page = await friend.newPage();
    await openClub(page, club.id);
    const feed = page.getByRole("list", { name: "รายการ Activity" });
    await expect(feed.locator("[data-activity-id]")).toHaveCount(1); // the friend's own join

    // A new member joins: an item, and the club's count goes up (E13 below).
    await joinClub(member.request, club);
    await expect(feed.getByText(`${ACCOUNTS.member.displayName} เข้าร่วม Club`)).toBeVisible({
      timeout: 2000,
    });
    await expect(page.getByText("3 คน", { exact: false }).first()).toBeVisible();

    // They check in and leave: the item says they left, and so does their check-in's label (US-5.1).
    await checkIn(member.request, club, "วิ่งแล้ว");
    await expect(feed.getByText("“วิ่งแล้ว”")).toBeVisible({ timeout: 2000 });
    await leaveClub(member.request, club);
    await expect(feed.getByText(`${ACCOUNTS.member.displayName} ออกจาก Club`)).toBeVisible({
      timeout: 2000,
    });
    const theirCheckIn = feed.locator("[data-activity-id]").filter({ hasText: "“วิ่งแล้ว”" });
    await expect(theirCheckIn.getByText("ออกจาก Club แล้ว")).toBeVisible();

    // They come back with the old link: a new join item, and the label clears without a reload.
    await joinClub(member.request, club);
    await expect(feed.getByText(`${ACCOUNTS.member.displayName} เข้าร่วม Club`)).toHaveCount(2, {
      timeout: 2000,
    });
    await expect(theirCheckIn.getByText("ออกจาก Club แล้ว")).toHaveCount(0);

    // The owner edits the club: the header changes and one item names the fields (US-9.1 AC1).
    await editClub(owner.request, club, { name: `${E2E_CLUB_NAME} เย็น`, emoji: "🚴" });
    await expect(feed.getByText("แก้ข้อมูล Club: ชื่อ, Emoji")).toBeVisible({ timeout: 2000 });
    await expect(page.getByRole("heading", { name: `🚴 ${E2E_CLUB_NAME} เย็น` })).toBeVisible();

    // A new goal that starts later: the bar and the item; then back to the current one: the item stays.
    await changeGoal(owner.request, club, "weekly", 3);
    await expect(feed.getByText("เป้าของ Club จะเปลี่ยนเป็น 📆 อย่างน้อย 3 ครั้ง/สัปดาห์")).toBeVisible({
      timeout: 2000,
    });
    await expect(page.getByRole("status").filter({ hasText: "จะเปลี่ยนเป็น" })).toBeVisible();
    await changeGoal(owner.request, club, "daily", 1);
    await expect(feed.getByText("ยกเลิกเป้าใหม่ เป้ายังเป็น ทุกวัน เหมือนเดิม")).toBeVisible({
      timeout: 2000,
    });
    await expect(page.getByRole("status").filter({ hasText: "จะเปลี่ยนเป็น" })).toHaveCount(0);
    await expect(feed.getByText("เป้าของ Club จะเปลี่ยนเป็น 📆")).toBeVisible(); // not deleted

    const live = await feedSnapshot(page);
    await page.reload();
    await expect(feed).toBeVisible();
    expect(await feedSnapshot(page)).toEqual(live);
    await deleteE2EClubs(owner.request);
  });
});
