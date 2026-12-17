import { expect, type Page, type Request } from "@playwright/test";

/** The feed as the member sees it: each item's id and text without its relative time. */
export async function feedSnapshot(page: Page): Promise<{ id: string; text: string }[]> {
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

export type StreamWindow = Window & { __streamReady?: number; __dropClubStream?: () => void };

/**
 * Wraps the page's fetch (test only, before the app loads) for the club
 * stream: counts the "ready" events the page receives (window.__streamReady)
 * and lets the test abort the open stream like a dropped connection
 * (window.__dropClubStream()). Playwright's setOffline does not cut a fetch
 * stream that is already open (checked with Chromium).
 */
export async function watchTheStream(page: Page): Promise<void> {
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
export async function openClub(page: Page, clubId: string): Promise<string[]> {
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
