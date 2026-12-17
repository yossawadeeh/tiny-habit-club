import { expect, test, type Page, type Request } from "@playwright/test";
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

/** The feed as the member sees it: each item's id and text without its relative time. */
async function feedSnapshot(page: Page): Promise<{ id: string; text: string }[]> {
  return page.locator("[data-activity-id]").evaluateAll((items) =>
    items.map((li) => {
      const copy = li.cloneNode(true) as HTMLElement;
      copy.querySelectorAll("time").forEach((t) => {
        t.remove();
      });
      return { id: li.getAttribute("data-activity-id") ?? "", text: copy.textContent.trim() };
    }),
  );
}

/**
 * Playwright's setOffline does not cut a fetch stream that is already open
 * (checked with Chromium), so the page's fetch is wrapped (test only, before
 * the app loads) to let the test abort the open club stream like a dropped
 * connection: window.__dropClubStream().
 */
async function allowDroppingTheStream(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const open: AbortController[] = [];
    const original = window.fetch.bind(window);
    window.fetch = (input, init) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      if (!url.endsWith("/stream")) return original(input, init);
      const cut = new AbortController();
      init?.signal?.addEventListener("abort", () => {
        cut.abort();
      });
      open.push(cut);
      return original(input, { ...init, signal: cut.signal });
    };
    (window as unknown as { __dropClubStream: () => void }).__dropClubStream = () => {
      for (const c of open.splice(0)) c.abort();
    };
  });
}

/**
 * Opens the club page once its stream is live and every load of the feed has
 * settled (the feed loads again if the stream opens while it is loading).
 * Returns the item fetches made from then on: only a stream event makes one.
 */
async function openClub(page: Page, clubId: string): Promise<string[]> {
  const feedUrl = (url: string) => url.endsWith(`/clubs/${clubId}/activities`);
  let started = 0;
  let settled = 0;
  page.on("request", (r) => {
    if (feedUrl(r.url())) started += 1;
  });
  const settle = (r: Request) => {
    if (feedUrl(r.url())) settled += 1;
  };
  page.on("requestfinished", settle);
  page.on("requestfailed", settle);
  const streamOpen = page.waitForResponse((r) => r.url().endsWith(`/clubs/${clubId}/stream`));
  await page.goto(`/clubs/${clubId}`);
  await streamOpen;
  await expect(page.getByRole("heading", { name: "⚡ Activity" })).toBeVisible();
  await expect.poll(() => started >= 1 && settled === started).toBe(true);
  const itemFetches: string[] = [];
  page.on("request", (r) => {
    if (/\/activities\/\d+$/.test(r.url())) itemFetches.push(r.url());
  });
  return itemFetches;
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
    await expect(page.getByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!")).toBeVisible();

    await checkIn(owner.request, club, "วิ่งเช้า 3 กม.");
    const feed = page.getByRole("list", { name: "รายการ Activity" });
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
    await allowDroppingTheStream(page);
    const itemFetches = await openClub(page, club.id);
    await expect(page.getByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!")).toBeVisible();

    // The friend's connection drops, and stays down: reconnecting fails while offline.
    await friend.setOffline(true);
    await page.evaluate(() => {
      (window as unknown as { __dropClubStream: () => void }).__dropClubStream();
    });
    await expect(page.getByText("กำลังเชื่อมต่อใหม่…")).toBeVisible({ timeout: 5000 });

    // Meanwhile: the owner checks in and edits the message; the member checks in and cancels.
    const ownerCI = await checkIn(owner.request, club, "ก่อนแก้");
    await editCheckIn(owner.request, club, ownerCI, "วิ่ง 5 กม. แก้แล้ว");
    const memberCI = await checkIn(member.request, club, "กดผิด");
    await cancelCheckIn(member.request, club, memberCI);

    // Back online: the stream resumes with Last-Event-ID and replays what was missed.
    await friend.setOffline(false);
    await expect(page.getByText("กำลังเชื่อมต่อใหม่…")).toBeHidden({ timeout: 10_000 });
    const feed = page.getByRole("list", { name: "รายการ Activity" });
    await expect(feed.getByText("“วิ่ง 5 กม. แก้แล้ว”")).toBeVisible({ timeout: 5000 });
    await expect(feed.locator("[data-activity-id]")).toHaveCount(1);
    await expect(feed).not.toContainText("กดผิด");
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
