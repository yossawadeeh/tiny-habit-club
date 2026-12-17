import { expect, test, type APIRequestContext, type Page, type Request } from "@playwright/test";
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

/** How many items the club's feed has, as the API returns them. */
async function countFeedItems(member: APIRequestContext, clubId: string): Promise<number> {
  const res = await member.get(`/api/clubs/${clubId}/activities`);
  expect(res.ok(), await res.text()).toBe(true);
  return ((await res.json()) as { data: { item: { items: unknown[] } } }).data.item.items.length;
}

type StreamWindow = Window & { __streamReady?: number; __dropClubStream?: () => void };

/**
 * Wraps the page's fetch (test only, before the app loads) for the club
 * stream: counts the "ready" events the page receives (window.__streamReady)
 * and lets the test abort the open stream like a dropped connection
 * (window.__dropClubStream()). Playwright's setOffline does not cut a fetch
 * stream that is already open (checked with Chromium).
 */
async function watchTheStream(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const w = window as StreamWindow;
    const open: AbortController[] = [];
    const original = window.fetch.bind(window);
    w.__streamReady = 0;
    w.__dropClubStream = () => {
      for (const c of open.splice(0)) c.abort();
    };
    window.fetch = async (input, init) => {
      const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
      if (!url.endsWith("/stream")) return original(input, init);
      const cut = new AbortController();
      init?.signal?.addEventListener("abort", () => {
        cut.abort();
      });
      open.push(cut);
      const res = await original(input, { ...init, signal: cut.signal });
      if (!res.body) return res;
      const [watched, forApp] = res.body.tee();
      void (async () => {
        const reader = watched.getReader();
        const decoder = new TextDecoder();
        let text = "";
        try {
          for (;;) {
            const { done, value } = await reader.read();
            if (done) return;
            text += decoder.decode(value, { stream: true });
            const at = text.lastIndexOf("event: ready\n");
            if (at >= 0) {
              w.__streamReady = (w.__streamReady ?? 0) + text.split("event: ready\n").length - 1;
              text = text.slice(at + "event: ready\n".length);
            }
          }
        } catch {
          // dropped: the app reconnects with a new fetch
        }
      })();
      return new Response(forApp, {
        status: res.status,
        statusText: res.statusText,
        headers: res.headers,
      });
    };
  });
}

/**
 * Opens the club page once its stream is live (the page got "ready") and every
 * load of the feed has settled, the reload that "ready" starts included, with
 * no new load for a moment. Returns the item fetches made from then on: only a
 * stream event makes one.
 */
async function openClub(page: Page, clubId: string): Promise<string[]> {
  await watchTheStream(page);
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
  await page.goto(`/clubs/${clubId}`);
  await page.waitForFunction(() => ((window as StreamWindow).__streamReady ?? 0) >= 1);
  await expect(page.getByRole("heading", { name: "⚡ Activity" })).toBeVisible();
  let seen = -1;
  await expect
    .poll(
      () => {
        const quiet = started >= 1 && settled === started && started === seen;
        seen = started;
        return quiet;
      },
      { intervals: [300] },
    )
    .toBe(true);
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
    const itemFetches = await openClub(page, club.id);
    await expect(page.getByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!")).toBeVisible();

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
    // Only the owner's item: the member's cancelled one is gone.
    await expect(feed.locator("[data-activity-id]")).toHaveCount(1);
    await expect(feed.locator("[data-activity-id]")).toContainText(ACCOUNTS.owner.displayName);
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
