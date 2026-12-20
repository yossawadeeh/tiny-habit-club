import { expect, test, type BrowserContext, type Page } from "@playwright/test";
import {
  ACCOUNTS,
  checkIn,
  createClub,
  deleteE2EClubs,
  E2E_CLUB_NAME,
  signedInContext,
  type E2EClub,
} from "./helpers";

// Login, register and Home animation (task 064, PRD 7.1 M13-M15, [C #64]): what only a real
// browser shows. Decoration must never push the page sideways or sit on a field, button or link;
// with "reduce motion" nothing runs and everything is there at once; normally the flowers move,
// the error shows at once, and a hidden tab pauses the loops.

const WIDTHS = [360, 1280];
const DECOR = "[data-decor]";

async function ready(page: Page): Promise<void> {
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.evaluate(() => document.fonts.ready);
}

/** Decorations that are on the page (a few are display:none on a phone) and how many are running. */
async function runningDecor(page: Page): Promise<{ decor: number; running: number }> {
  return page.evaluate((selector) => {
    const decor = [...document.querySelectorAll<HTMLElement>(selector)].filter(
      (el) => el.getClientRects().length > 0,
    );
    const running = decor.filter((el) => el.getAnimations().some((a) => a.playState === "running"));
    return { decor: decor.length, running: running.length };
  }, DECOR);
}

async function runningAnimations(page: Page): Promise<number> {
  return page.evaluate(
    () => document.getAnimations().filter((a) => a.playState === "running").length,
  );
}

async function expectNoSidewaysScroll(page: Page): Promise<void> {
  const m = await page.evaluate(() => ({
    scrollWidth: document.documentElement.scrollWidth,
    innerWidth: window.innerWidth,
  }));
  expect(m.scrollWidth, "page scrolls sideways").toBeLessThanOrEqual(m.innerWidth);
}

/** Decorations whose box (as it is at this moment) overlaps something the user must read or press. */
async function overlaps(page: Page, targets: string): Promise<string[]> {
  return page.evaluate(
    ([decorSelector, targetSelector]) => {
      const hits: string[] = [];
      const decor = [...document.querySelectorAll<HTMLElement>(decorSelector)].filter(
        (el) => el.getClientRects().length > 0,
      );
      for (const d of decor) {
        // What shows is what the nearest overflow:hidden box lets through.
        let a = d.getBoundingClientRect();
        for (let up = d.parentElement; up; up = up.parentElement) {
          if (getComputedStyle(up).overflow === "hidden") {
            const c = up.getBoundingClientRect();
            a = new DOMRect(
              Math.max(a.left, c.left),
              Math.max(a.top, c.top),
              Math.max(0, Math.min(a.right, c.right) - Math.max(a.left, c.left)),
              Math.max(0, Math.min(a.bottom, c.bottom) - Math.max(a.top, c.top)),
            );
            break;
          }
        }
        if (a.width === 0 || a.height === 0) continue;
        for (const t of document.querySelectorAll<HTMLElement>(targetSelector)) {
          if (t.getClientRects().length === 0) continue;
          // Text boxes are as wide as their line (a block spans the card): measure the words.
          let b = t.getBoundingClientRect();
          if (/^(H1|H2|P)$/.test(t.tagName)) {
            const range = document.createRange();
            range.selectNodeContents(t);
            b = range.getBoundingClientRect();
          }
          const apart =
            a.right <= b.left || a.left >= b.right || a.bottom <= b.top || a.top >= b.bottom;
          if (!apart)
            hits.push(`${d.textContent} over ${t.tagName} ${t.textContent.trim().slice(0, 30)}`);
        }
      }
      return hits;
    },
    [DECOR, targets],
  );
}

/** Pretends the tab is hidden, as the browser does when the user switches away. */
async function hideTab(page: Page): Promise<void> {
  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", { value: "hidden", configurable: true });
    document.dispatchEvent(new Event("visibilitychange"));
  });
}

for (const width of WIDTHS) {
  test.describe(`login and register animation at ${String(width)} px`, () => {
    test.use({ viewport: { width, height: 800 } });

    for (const path of ["/login", "/register"]) {
      test(`${path}: decorations move, none sits on the form, no sideways scroll`, async ({
        page,
      }) => {
        await page.goto(path);
        await ready(page);
        const { decor, running } = await runningDecor(page);
        expect(decor).toBeGreaterThanOrEqual(width >= 768 ? 6 : 3);
        expect(running).toBe(decor);
        await expectNoSidewaysScroll(page);

        // Sample the overlap at several moments of the loops (they turn and drift).
        for (let i = 0; i < 4; i++) {
          expect(
            await overlaps(page, "form input, form button, form a, form label, h1, h2, p"),
            path,
          ).toEqual([]);
          await page.waitForTimeout(900);
        }

        // The entrance is over: the card is fully shown and left no transform behind.
        await expect(page.locator("form").locator("..")).toHaveCSS("opacity", "1");
        await expect(page.locator("form").locator("..")).toHaveCSS("transform", "none");
        // Fields keep the text size they had (15px) and the button its tap size.
        await expect(page.getByLabel("Email")).toHaveCSS("font-size", "15px");
        const button = page.locator("form button[type=submit]");
        expect((await button.boundingBox())?.height).toBeGreaterThanOrEqual(44);
      });

      test(`${path}: a hidden tab pauses every loop`, async ({ page }) => {
        await page.goto(path);
        await ready(page);
        expect((await runningDecor(page)).running).toBeGreaterThan(0);
        await hideTab(page);
        await expect.poll(() => runningAnimations(page)).toBe(0);
      });

      test.describe("with reduce motion on", () => {
        test.use({ reducedMotion: "reduce" });

        test(`${path}: nothing runs and everything is there at once`, async ({ page }) => {
          await page.goto(path);
          await ready(page);
          const { decor, running } = await runningDecor(page);
          expect(decor).toBeGreaterThanOrEqual(width >= 768 ? 6 : 3);
          expect(running).toBe(0);
          expect(await runningAnimations(page)).toBe(0);
          await expect(page.locator("form").locator("..")).toHaveCSS("opacity", "1");
          await expect(page.getByLabel("Email")).toBeVisible();
          await expectNoSidewaysScroll(page);
        });
      });
    }

    test("a wrong password shows its error at once, still and fully visible", async ({ page }) => {
      await page.goto("/login");
      await ready(page);
      await page.getByLabel("Email").fill(`nobody-${String(Date.now())}@tiny-habit.test`);
      await page.getByLabel("Password").fill("not-the-password-1");
      await page.getByRole("button", { name: "เข้าสู่ระบบ" }).click();
      const alert = page.getByRole("alert");
      await expect(alert).toBeVisible();
      await expect(alert).toHaveCSS("opacity", "1");
      expect(await alert.evaluate((el) => el.getAnimations({ subtree: true }).length)).toBe(0);
    });
  });
}

test.describe("home animation", () => {
  let owner: BrowserContext;
  let club: E2EClub;

  test.beforeAll(async ({ browser }) => {
    // Not ACCOUNTS.owner: the other specs already use up its new clubs a day.
    owner = await signedInContext(browser, ACCOUNTS.member);
    club = await createClub(owner.request);
    // A second club (cleaned up with the first: same name prefix) and a streak on the first.
    const second = await owner.request.post("/api/clubs", {
      data: { name: `${E2E_CLUB_NAME} สอง`, emoji: "📚", goalType: "weekly", goalTarget: 3 },
    });
    expect(second.ok(), await second.text()).toBe(true);
    await checkIn(owner.request, club);
  });

  test.afterAll(async () => {
    await deleteE2EClubs(owner.request);
    await owner.close();
  });

  for (const width of WIDTHS) {
    test.describe(`at ${String(width)} px`, () => {
      test.use({ viewport: { width, height: 800 } });

      test("cards rise in then stay still; only the flower, the leaf and the 🔥 loop", async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto("/home");
        await ready(page);
        await expect(page.getByRole("heading", { level: 2 }).first()).toBeVisible();
        const { decor, running } = await runningDecor(page);
        expect(decor).toBeGreaterThanOrEqual(width >= 768 ? 2 : 1); // flower (+ leaf on desktop)
        expect(running).toBe(decor);
        await expectNoSidewaysScroll(page);
        expect(await overlaps(page, "main h1, main h2, main a, main button")).toEqual([]);

        // Entrance over: every card visible, nothing left transformed, and no animation on any
        // card text, number, bar, button or avatar (only the 🔥 chip's flame loops).
        await page.waitForTimeout(1500);
        for (const card of await page.locator("main section").all()) {
          await expect(card).toHaveCSS("opacity", "1");
          await expect(card).toHaveCSS("transform", "none");
        }
        const stray = await page.evaluate(() =>
          [...document.querySelectorAll<HTMLElement>("main section *")]
            .filter(
              (el) =>
                el.getAnimations().some((a) => a.playState === "running") &&
                el.getAttribute("aria-hidden") !== "true",
            )
            .map((el) => el.tagName + " " + el.textContent.slice(0, 20)),
        );
        expect(stray).toEqual([]);
        // The flame moves on the card that has a streak.
        const flames = await page.locator("main section span.animate-flicker").count();
        expect(flames).toBeGreaterThanOrEqual(1);
        await page.close();
      });

      test("a hidden tab pauses the loops", async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto("/home");
        await ready(page);
        await expect(page.getByRole("heading", { level: 2 }).first()).toBeVisible();
        await hideTab(page);
        await expect.poll(() => runningAnimations(page)).toBe(0);
        await page.close();
      });

      test("with reduce motion on, nothing runs and the cards are there at once", async ({
        browser,
      }) => {
        const context = await browser.newContext({ reducedMotion: "reduce" });
        const login = await context.request.post("/api/auth/login", {
          data: { email: ACCOUNTS.member.email, password: ACCOUNTS.member.password },
        });
        expect(login.ok()).toBe(true);
        const page = await context.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto("/home");
        await ready(page);
        const cards = page.locator("main section");
        await expect(cards).toHaveCount(2);
        for (const card of await cards.all()) await expect(card).toHaveCSS("opacity", "1");
        expect(await runningAnimations(page)).toBe(0);
        const { decor, running } = await runningDecor(page);
        expect(decor).toBeGreaterThanOrEqual(1);
        expect(running).toBe(0);
        await expectNoSidewaysScroll(page);
        await context.close();
      });
    });
  }
});
