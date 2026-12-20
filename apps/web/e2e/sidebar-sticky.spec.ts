import { expect, test, type BrowserContext, type Locator, type Page } from "@playwright/test";
import {
  ACCOUNTS,
  createClub,
  deleteE2EClubs,
  E2E_CLUB_NAME,
  signedInContext,
  type E2EClub,
} from "./helpers";

// The left menu stays on screen while the page scrolls (task 067, [C #67], PRD 6.1):
// the club list scrolls inside it, and "＋ สร้าง Club ใหม่" and the account button
// are always in view. Needs a real browser: it is about layout and scrolling.

const EXTRA_CLUBS = 6;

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

/** The page is made much taller than the window, like a long Club or Profile page. */
async function openLongPage(page: Page): Promise<void> {
  await page.goto(`/clubs/${club.id}`);
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.addStyleTag({ content: "main { min-height: 3000px; }" });
  const scrollable = await page.evaluate(
    () => document.documentElement.scrollHeight - window.innerHeight,
  );
  expect(scrollable).toBeGreaterThan(1500);
}

async function scrollToEnd(page: Page): Promise<void> {
  await page.evaluate(() => {
    window.scrollTo(0, document.documentElement.scrollHeight);
  });
  await expect.poll(() => page.evaluate(() => Math.round(window.scrollY))).toBeGreaterThan(1500);
}

async function expectInWindow(page: Page, target: Locator, what: string): Promise<void> {
  const box = await target.boundingBox();
  const size = page.viewportSize();
  if (!box || !size) throw new Error(`no box for ${what}`);
  expect(box.y, `${what}: top edge`).toBeGreaterThanOrEqual(0);
  expect(box.y + box.height, `${what}: bottom edge`).toBeLessThanOrEqual(size.height);
  expect(box.x, `${what}: left edge`).toBeGreaterThanOrEqual(0);
  expect(box.x + box.width, `${what}: right edge`).toBeLessThanOrEqual(size.width);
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

for (const { width, height, label } of [
  { width: 1280, height: 720, label: "desktop 1280x720" },
  { width: 1024, height: 720, label: "tablet 1024x720 (icons only)" },
  { width: 1280, height: 500, label: "short window 1280x500" },
]) {
  test.describe(label, () => {
    test.use({ viewport: { width, height } });

    test("create and account stay in view at the top, and after scrolling a long page", async () => {
      const page = await owner.newPage();
      await openLongPage(page);
      const menu = page.getByRole("navigation", { name: "เมนูหลัก" });
      await expectInWindow(page, menu, "the whole left menu (top of page)");
      await expectBottomButtonsReachable(page);

      await scrollToEnd(page);
      await expectInWindow(page, menu, "the whole left menu (end of page)");
      await expectBottomButtonsReachable(page);

      // The account menu still opens upward, fully visible, and is not clipped.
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
      const page = await owner.newPage();
      await openLongPage(page);
      await scrollToEnd(page);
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

test.describe("short page", () => {
  test.use({ viewport: { width: 1280, height: 720 } });

  test("the menu is not taller than the frame, and the page does not start scrolling", async () => {
    const page = await owner.newPage();
    await page.goto("/account/profile");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    const m = await page.evaluate(() => {
      const nav = document.querySelector('nav[aria-label="เมนูหลัก"]');
      const frame = nav?.parentElement?.parentElement;
      if (!nav || !frame) throw new Error("no frame");
      const n = nav.getBoundingClientRect();
      const f = frame.getBoundingClientRect();
      return {
        navBottom: n.bottom,
        frameInnerBottom: f.bottom - 14,
        scrollable: document.documentElement.scrollHeight - window.innerHeight,
      };
    });
    expect(m.navBottom).toBeLessThanOrEqual(m.frameInnerBottom + 0.5);
    expect(m.scrollable).toBeLessThanOrEqual(0);
    await expectBottomButtonsReachable(page);
    await page.close();
  });
});
