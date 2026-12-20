import { expect, test, type BrowserContext, type Locator, type Page } from "@playwright/test";
import {
  ACCOUNTS,
  createClub,
  deleteE2EClubs,
  E2E_CLUB_NAME,
  signedInContext,
  type E2EClub,
} from "./helpers";

// The signed-in frame is fixed to the window on a tablet and a desktop; only the content
// scrolls (task 069, [C #69], PRD 6.1, 7.2). That keeps what task 067 gave: the left menu
// with "＋ สร้าง Club ใหม่" and the account button always in view. A phone is unchanged.
// Needs a real browser: it is about layout, scrolling and what paints on top.

const EXTRA_CLUBS = 6;
const MARGIN = 36; // the grey margin above and below the frame

let owner: BrowserContext;
let club: E2EClub;

test.beforeAll(async ({ browser }) => {
  // Not ACCOUNTS.owner: the other specs already use up its 10 new clubs a day.
  owner = await signedInContext(browser, ACCOUNTS.friend);
  club = await createClub(owner.request);
  // Many clubs, so the list in the menu has more than fits a short window.
  for (let i = 1; i <= EXTRA_CLUBS; i++) {
    const res = await owner.request.post("/api/clubs", {
      data: {
        name: `${E2E_CLUB_NAME} ${String(i)}`,
        emoji: "🏃",
        goalType: "daily",
        goalTarget: 1,
      },
    });
    expect(res.ok(), await res.text()).toBe(true);
  }
});

test.afterAll(async () => {
  await deleteE2EClubs(owner.request);
  await owner.close();
});

interface Box {
  x: number;
  y: number;
  width: number;
  height: number;
}

/** A page of the signed-in context at the describe's window size (a context made in beforeAll has the default one). */
function newPageFactory(size: { width: number; height: number }) {
  return async () => {
    const page = await owner.newPage();
    await page.setViewportSize(size);
    return page;
  };
}

/** The content is made much taller than the window, like a long Club or Profile page. */
async function openLongPage(page: Page): Promise<void> {
  await page.goto(`/clubs/${club.id}`);
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  // a spacer, not a min-height on <main>: that would override the shell's own min-h-0 and grow it
  await page.evaluate(() => {
    const spacer = document.createElement("div");
    spacer.setAttribute("data-e2e-spacer", "");
    spacer.style.cssText = "flex:none;height:3000px;";
    document.querySelector("main")?.append(spacer);
  });
}

const mainOf = (page: Page) => page.locator("main");
const frameOf = (page: Page) => page.locator("main").locator("xpath=..");
const navOf = (page: Page) => page.getByRole("navigation", { name: "เมนูหลัก" });

async function box(target: Locator, what: string): Promise<Box> {
  const b = await target.boundingBox();
  if (!b) throw new Error(`no box for ${what}`);
  return b;
}

async function scrollTopOf(page: Page): Promise<number> {
  return mainOf(page).evaluate((el) => Math.round(el.scrollTop));
}

async function windowScrollY(page: Page): Promise<number> {
  return page.evaluate(() => Math.round(window.scrollY));
}

async function scrollMainToEnd(page: Page): Promise<void> {
  await mainOf(page).evaluate((el) => {
    el.scrollTop = el.scrollHeight;
  });
  await expect.poll(() => scrollTopOf(page)).toBeGreaterThan(1500);
}

async function expectInWindow(page: Page, target: Locator, what: string): Promise<void> {
  const b = await box(target, what);
  const size = page.viewportSize();
  if (!size) throw new Error("no viewport");
  expect(b.y, `${what}: top edge`).toBeGreaterThanOrEqual(0);
  expect(b.y + b.height, `${what}: bottom edge`).toBeLessThanOrEqual(size.height);
  expect(b.x, `${what}: left edge`).toBeGreaterThanOrEqual(0);
  expect(b.x + b.width, `${what}: right edge`).toBeLessThanOrEqual(size.width);
}

/** The two buttons are in the window and a real click would land on them (not covered). */
async function expectBottomButtonsReachable(page: Page): Promise<void> {
  const create = page.getByRole("link", { name: /สร้าง Club ใหม่/ });
  const account = page.getByRole("button", { name: "เมนูบัญชี" });
  await expectInWindow(page, create, "สร้าง Club ใหม่");
  await expectInWindow(page, account, "ปุ่มบัญชี");
  await create.click({ trial: true });
  await account.click({ trial: true });
}

const same = (a: Box, b: Box, what: string) => {
  for (const k of ["x", "y", "width", "height"] as const) {
    expect(a[k], `${what}: ${k}`).toBeCloseTo(b[k], 0);
  }
};

for (const { width, height, label } of [
  { width: 1280, height: 720, label: "desktop 1280x720" },
  { width: 1024, height: 720, label: "tablet 1024x720 (icons only)" },
  { width: 1280, height: 500, label: "short window 1280x500" },
]) {
  test.describe(label, () => {
    const newPage = newPageFactory({ width, height });

    test("the frame and the grey canvas stay still while the content scrolls", async () => {
      const page = await newPage();
      await openLongPage(page);
      const frame = frameOf(page);
      const menu = navOf(page);
      const frameBefore = await box(frame, "frame");
      const menuBefore = await box(menu, "menu");
      // the grey margin: 36px above and below, the frame is exactly the window minus both
      expect(frameBefore.y).toBeCloseTo(MARGIN, 0);
      expect(frameBefore.height).toBeCloseTo(height - 2 * MARGIN, 0);
      // the page itself never scrolls; the content does
      expect(
        await page.evaluate(() => document.documentElement.scrollHeight - window.innerHeight),
      ).toBeLessThanOrEqual(0);

      await scrollMainToEnd(page);
      expect(await windowScrollY(page)).toBe(0);
      same(await box(frame, "frame"), frameBefore, "frame after scrolling");
      same(await box(menu, "menu"), menuBefore, "menu after scrolling");
      await expectInWindow(page, menu, "the whole left menu");
      await expectBottomButtonsReachable(page);
      await page.close();
    });

    test("the account menu still opens upward, fully visible and not clipped", async () => {
      const page = await newPage();
      await openLongPage(page);
      await scrollMainToEnd(page);
      await page.getByRole("button", { name: "เมนูบัญชี" }).click();
      const items = page.getByRole("menu");
      await expect(items).toBeVisible();
      await expectInWindow(page, items, "the account menu");
      for (const name of [/โปรไฟล์ของฉัน/, /เปลี่ยนรหัสผ่าน/, /เข้าร่วม Club/, /ออกจากระบบ/]) {
        const item = page.getByRole("menuitem", { name });
        await expect(item).toBeVisible();
        await expectInWindow(page, item, `account menu item ${String(name)}`);
        await item.click({ trial: true });
      }
      await page.close();
    });

    test("only the club list scrolls inside the menu", async () => {
      const page = await newPage();
      await openLongPage(page);
      await scrollMainToEnd(page);
      const list = page.getByTestId("sidebar-club-list");
      const own = await list.evaluate((el) => ({
        scrolls: getComputedStyle(el).overflowY === "auto",
        client: el.clientHeight,
        scroll: el.scrollHeight,
      }));
      expect(own.scrolls).toBe(true);
      if (height <= 500) {
        // not all clubs fit: the list has its own scroll bar and the last club is reachable
        expect(own.scroll).toBeGreaterThan(own.client);
        const last = list.getByRole("link").last();
        await last.scrollIntoViewIfNeeded();
        await expectInWindow(page, last, "last club in the list");
      }
      await expectBottomButtonsReachable(page);
      await page.close();
    });
  });
}

test.describe("desktop 1280x720: wheel, pages and keyboard", () => {
  const newPage = newPageFactory({ width: 1280, height: 720 });

  test("the wheel over the content scrolls the content; over the grey margin nothing moves", async () => {
    const page = await newPage();
    await openLongPage(page);
    const frameBefore = await box(frameOf(page), "frame");
    const main = await box(mainOf(page), "main");

    await page.mouse.move(main.x + main.width / 2, main.y + main.height / 2);
    await page.mouse.wheel(0, 600);
    await expect.poll(() => scrollTopOf(page)).toBeGreaterThan(300);
    expect(await windowScrollY(page)).toBe(0);
    const after = await scrollTopOf(page);

    // the grey margin (outside the frame, to its left and above it)
    for (const [x, y] of [
      [8, 360],
      [640, 12],
    ]) {
      await page.mouse.move(x, y);
      await page.mouse.wheel(0, 600);
    }
    await page.waitForTimeout(250);
    expect(await scrollTopOf(page)).toBe(after);
    expect(await windowScrollY(page)).toBe(0);
    same(await box(frameOf(page), "frame"), frameBefore, "frame after wheel");
    await page.close();
  });

  test("a new page, and another club from the menu, start at the top of the content", async () => {
    const page = await newPage();
    await openLongPage(page);
    await scrollMainToEnd(page);
    await navOf(page)
      .getByRole("link", { name: /หน้าแรก/ })
      .click();
    await expect(page).toHaveURL(/\/home$/);
    await expect.poll(() => scrollTopOf(page)).toBe(0);

    await scrollMainToEnd(page);
    const other = navOf(page).getByTestId("sidebar-club-list").getByRole("link").nth(1);
    await other.click();
    await expect(page).toHaveURL(/\/clubs\//);
    await expect.poll(() => scrollTopOf(page)).toBe(0);
    await page.close();
  });

  test("the keyboard scrolls the content when nothing is focused, and after a click on a club in the menu", async () => {
    const page = await newPage();
    await openLongPage(page);
    // fresh page, nothing focused: the browser alone would send these to the (hidden) window
    expect(await page.evaluate(() => document.activeElement === document.body)).toBe(true);
    await page.keyboard.press("PageDown");
    await expect.poll(() => scrollTopOf(page)).toBeGreaterThan(300);
    await page.keyboard.press("End");
    await expect.poll(() => scrollTopOf(page)).toBeGreaterThan(2500);
    await page.keyboard.press("Home");
    await expect.poll(() => scrollTopOf(page)).toBe(0);
    await page.keyboard.press("Space");
    await expect.poll(() => scrollTopOf(page)).toBeGreaterThan(300);
    expect(await windowScrollY(page)).toBe(0);

    // a click on a club in the menu leaves the focus on that link, in the menu
    await navOf(page).getByTestId("sidebar-club-list").getByRole("link").nth(2).click();
    await expect(page).toHaveURL(/\/clubs\//);
    await expect.poll(() => scrollTopOf(page)).toBe(0);
    await page.evaluate(() => {
      const spacer = document.createElement("div");
      spacer.style.cssText = "flex:none;height:3000px;";
      document.querySelector("main")?.append(spacer);
    });
    await page.keyboard.press("PageDown");
    await expect.poll(() => scrollTopOf(page)).toBeGreaterThan(300);
    expect(await windowScrollY(page)).toBe(0);
    await page.close();
  });

  test("the keyboard scrolls the content: PageDown after a click on an empty spot, and Tab to an off-screen link", async () => {
    const page = await newPage();
    await openLongPage(page);
    // click on the grey inside the frame (the content's own padding), where nothing is focusable
    const main = await box(mainOf(page), "main");
    await page.mouse.click(main.x + 2, main.y + main.height - 40);
    await page.keyboard.press("PageDown");
    await expect.poll(() => scrollTopOf(page)).toBeGreaterThan(200);
    expect(await windowScrollY(page)).toBe(0);
    await page.keyboard.press("PageUp");
    await expect.poll(() => scrollTopOf(page)).toBe(0);

    // Tab to something below the fold scrolls the content to it
    await page.evaluate(() => {
      const a = document.createElement("a");
      a.href = "#end";
      a.textContent = "จุดท้ายหน้า";
      a.style.cssText = "display:block;margin-top:2400px;";
      document.querySelector("main")?.append(a);
    });
    const end = page.getByRole("link", { name: "จุดท้ายหน้า" });
    await end.focus();
    await expect.poll(() => scrollTopOf(page)).toBeGreaterThan(1500);
    expect(await windowScrollY(page)).toBe(0);
    await expectInWindow(page, end, "the focused link");
    await page.close();
  });

  test("a short page: the menu fills the frame and nothing scrolls", async () => {
    const page = await newPage();
    await page.goto("/account/profile");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    const frame = await box(frameOf(page), "frame");
    const menu = await box(navOf(page), "menu");
    expect(menu.y + menu.height).toBeCloseTo(frame.y + frame.height - 14, 0);
    expect(menu.y).toBeCloseTo(frame.y + 14, 0);
    const m = await mainOf(page).evaluate((el) => ({
      over: el.scrollHeight - el.clientHeight,
      win: document.documentElement.scrollHeight - window.innerHeight,
    }));
    expect(m.over).toBeLessThanOrEqual(0);
    expect(m.win).toBeLessThanOrEqual(0);
    await expectBottomButtonsReachable(page);
    await page.close();
  });
});

test.describe("the account menu is above the content (a lifted card does not cover it)", () => {
  for (const { width, label } of [
    { width: 1280, label: "desktop 1280" },
    { width: 1024, label: "tablet 1024 (the menu reaches into the content)" },
  ]) {
    test.describe(label, () => {
      const newPage = newPageFactory({ width, height: 720 });

      test("the menu items are painted on top of the hovered card", async () => {
        const page = await newPage();
        await page.goto("/home");
        const cards = page.locator("main section.hover-lift");
        await expect(cards.nth(1)).toBeVisible();
        // make sure the first card reaches down to where the menu opens
        await page.addStyleTag({ content: ".hover-lift { min-height: 640px; }" });
        await page.getByRole("button", { name: "เมนูบัญชี" }).click();
        const menu = page.getByRole("menu");
        await expect(menu).toBeVisible();
        const first = cards.first();
        const fb = await box(first, "first card");
        await first.hover({ position: { x: fb.width - 24, y: 24 } });
        // the card is lifted now (hover-lift): its layer must still be under the menu
        await expect
          .poll(() => first.evaluate((el) => getComputedStyle(el).translate))
          .not.toBe("none");
        const items = page.getByRole("menuitem");
        const count = await items.count();
        expect(count).toBeGreaterThanOrEqual(4);
        for (let i = 0; i < count; i++) {
          const b = await box(items.nth(i), `menu item ${String(i)}`);
          const inMenu = await page.evaluate(
            ([x, y]) => !!document.elementFromPoint(x, y)?.closest('[role="menu"]'),
            [b.x + b.width / 2, b.y + b.height / 2],
          );
          expect(inMenu, `menu item ${String(i)} is on top at its centre`).toBe(true);
        }
        // and the part of the menu that reaches over the content
        const mb = await box(menu, "menu");
        const edge = await page.evaluate(
          ([x, y]) => !!document.elementFromPoint(x, y)?.closest('[role="menu"]'),
          [mb.x + mb.width - 6, mb.y + mb.height / 2],
        );
        expect(edge, "the menu's right edge (over the content) is on top").toBe(true);
        await page.close();
      });
    });
  }
});

test.describe("phone 390: the page scrolls as before", () => {
  const newPage = newPageFactory({ width: 390, height: 844 });

  test("the window scrolls, the bottom bar stays, there is no fixed frame", async () => {
    const page = await newPage();
    await openLongPage(page);
    const bottom = page.getByRole("navigation", { name: "เมนูล่าง" });
    const before = await box(bottom, "bottom bar");
    await page.evaluate(() => {
      window.scrollTo(0, document.documentElement.scrollHeight);
    });
    await expect.poll(() => windowScrollY(page)).toBeGreaterThan(1500);
    same(await box(bottom, "bottom bar"), before, "bottom bar after scrolling");
    expect(before.y + before.height).toBeCloseTo(844, 0);
    // main does not scroll by itself on a phone
    expect(await scrollTopOf(page)).toBe(0);
    await page.close();
  });
});
