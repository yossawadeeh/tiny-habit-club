import { expect, test, type Page } from "@playwright/test";

// Landing animation (task 060, PRD 7.1 M8-M12, [C #59]): what only a real browser shows.
// Decoration must never push the page sideways; with "reduce motion" nothing runs and all
// content is there at once; without it the flowers really are moving and the reveals play.

const WIDTHS = [360, 1280];

/** The flowers, leaves, sparkles and flames (Decor in the landing feature marks itself data-decor). */
const DECOR = "[data-decor]";

async function open(page: Page): Promise<void> {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.evaluate(() => document.fonts.ready);
}

/** How many of the decorations have an animation that is running right now. */
async function runningDecor(page: Page): Promise<{ decor: number; running: number }> {
  return page.evaluate((selector) => {
    // (some are display:none on a phone: those are not on the page)
    const decor = [...document.querySelectorAll<HTMLElement>(selector)].filter(
      (el) => el.getClientRects().length > 0,
    );
    const running = decor.filter((el) => el.getAnimations().some((a) => a.playState === "running"));
    return { decor: decor.length, running: running.length };
  }, DECOR);
}

async function scrollThrough(page: Page): Promise<void> {
  await page.evaluate(async () => {
    const step = Math.max(200, Math.floor(window.innerHeight / 2));
    for (let y = 0; y <= document.documentElement.scrollHeight; y += step) {
      window.scrollTo(0, y);
      await new Promise((r) => setTimeout(r, 120));
    }
  });
}

async function expectNoSidewaysScroll(page: Page): Promise<void> {
  const m = await page.evaluate(() => ({
    scrollWidth: document.documentElement.scrollWidth,
    innerWidth: window.innerWidth,
  }));
  expect(m.scrollWidth, "page scrolls sideways").toBeLessThanOrEqual(m.innerWidth);
}

for (const width of WIDTHS) {
  test.describe(`landing animation at ${String(width)} px`, () => {
    test.use({ viewport: { width, height: 800 } });

    test("the flowers are moving, the page does not scroll sideways, the reveals play", async ({
      page,
    }) => {
      await open(page);
      const { decor, running } = await runningDecor(page);
      expect(decor).toBeGreaterThanOrEqual(5);
      expect(running).toBe(decor);
      // At least one flower is a rotating one: it has a `rotate` animation and a drift.
      const bloom = await page.evaluate(
        () => document.querySelector<HTMLElement>("[data-decor='bloom']")?.getAnimations().length,
      );
      expect(bloom).toBe(2);

      await expectNoSidewaysScroll(page);
      await scrollThrough(page);
      await expectNoSidewaysScroll(page);

      // After scrolling past them every card, step and the last section is fully visible.
      for (const li of await page.locator("main ul > li, main ol > li").all()) {
        await expect(li).toHaveCSS("opacity", "1");
      }
      await expect(page.locator("#landing-cta-title")).toHaveCSS("opacity", "1");
      await expect(page.getByRole("link", { name: "สร้าง Club แรก" })).toBeVisible();
    });

    test("the orange buttons keep their height and colour with the ring behind them", async ({
      page,
    }) => {
      await open(page);
      const link = page.getByRole("link", { name: "เริ่มสร้าง Club" });
      const box = await link.boundingBox();
      expect(box?.height).toBeGreaterThanOrEqual(58);
      expect(box?.height).toBeLessThanOrEqual(58.5);
      await expect(link).toHaveCSS("background-color", "rgb(217, 112, 31)");
    });

    test.describe("with reduce motion on", () => {
      test.use({ reducedMotion: "reduce" });

      test("nothing runs, everything is visible at once, the preview shows its end state", async ({
        page,
      }) => {
        await open(page);
        const { decor, running } = await runningDecor(page);
        expect(decor).toBeGreaterThanOrEqual(5);
        expect(running).toBe(0);
        // Not just the decorations: no animation of any kind is playing on the page.
        expect(
          await page.evaluate(
            () => document.getAnimations().filter((a) => a.playState === "running").length,
          ),
        ).toBe(0);

        // Without scrolling: all the content is already there (not waiting to be revealed).
        for (const li of await page.locator("main ul > li, main ol > li").all()) {
          await expect(li).toHaveCSS("opacity", "1");
        }
        await expect(page.locator("#landing-cta-title")).toHaveCSS("opacity", "1");
        await expect(page.getByText("2/3")).toHaveCount(1);
        await expectNoSidewaysScroll(page);
      });
    });
  });
}
