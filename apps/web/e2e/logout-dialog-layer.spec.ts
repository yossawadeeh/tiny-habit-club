import { expect, test, type BrowserContext, type Page } from "@playwright/test";
import { ACCOUNTS, createClub, deleteE2EClubs, signedInContext, type E2EClub } from "./helpers";

// The logout confirmation is drawn above the whole page, including the sticky left menu
// (task 068, regression of task 067). Needs a real browser: stacking is about painting.

let owner: BrowserContext;
let club: E2EClub;

test.beforeAll(async ({ browser }) => {
  // Its own account: the other specs already use up the daily new-club limit of the others.
  owner = await signedInContext(browser, ACCOUNTS.member);
  club = await createClub(owner.request);
});

test.afterAll(async () => {
  await deleteE2EClubs(owner.request);
  await owner.close();
});

interface Hit {
  inDialog: boolean;
  inSidebar: boolean;
  tag: string;
}

/** A page at an exact window size: the context is made in beforeAll, so test.use() would not reach it. */
async function pageAt(width: number, height: number): Promise<Page> {
  const page = await owner.newPage();
  await page.setViewportSize({ width, height });
  return page;
}

/** What the browser would hit at the middle of the element: the topmost thing there. */
async function topmostAtCenterOf(page: Page, selector: string): Promise<Hit> {
  return page.evaluate((sel) => {
    const target = document.querySelector(sel);
    if (!target) throw new Error(`no ${sel}`);
    const r = target.getBoundingClientRect();
    const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
    if (!top) throw new Error("nothing at point");
    return {
      inDialog: top.closest('[role="dialog"]') !== null,
      inSidebar: top.closest('nav[aria-label="เมนูหลัก"]') !== null,
      tag: top.tagName,
    };
  }, selector);
}

async function openLogoutConfirm(page: Page): Promise<void> {
  await page.getByRole("button", { name: "เมนูบัญชี" }).click();
  await page.getByRole("menuitem", { name: /ออกจากระบบ/ }).click();
  await expect(page.getByRole("dialog", { name: "ออกจากระบบไหม?" })).toBeVisible();
}

/** The open dialog: the club page's closed chat popup is a hidden one ([C #65]). */
const OPEN_DIALOG = '[role="dialog"]:not([hidden])';

async function expectDialogOnTop(page: Page): Promise<void> {
  const box = await topmostAtCenterOf(page, OPEN_DIALOG);
  expect(box, "centre of the dialog box").toMatchObject({ inDialog: true, inSidebar: false });
  const confirm = await topmostAtCenterOf(page, `${OPEN_DIALOG} button.bg-danger`);
  expect(confirm, "centre of the confirm button").toMatchObject({
    inDialog: true,
    inSidebar: false,
  });
  // The dim backdrop covers the sidebar's account box and the other side of the window.
  const account = page.getByRole("button", { name: "เมนูบัญชี" });
  const a = await account.boundingBox();
  if (!a) throw new Error("no account button box");
  const over = await page.evaluate(
    ({ x, y }) => {
      const top = document.elementFromPoint(x, y);
      return top?.closest('nav[aria-label="เมนูหลัก"]') !== null;
    },
    { x: a.x + a.width / 2, y: a.y + a.height / 2 },
  );
  expect(over, "the sidebar's account box is under the backdrop").toBe(false);
}

for (const { width, height, label } of [
  { width: 1280, height: 720, label: "desktop 1280x720" },
  { width: 1024, height: 720, label: "tablet 1024x720 (icons only)" },
]) {
  test.describe(label, () => {
    test("on the profile page the confirmation is above the account box, and Cancel closes it", async () => {
      const page = await pageAt(width, height);
      await page.goto("/account/profile");
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      await openLogoutConfirm(page);
      await expectDialogOnTop(page);
      await page.getByRole("button", { name: "ยกเลิก" }).click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
      await expect(page.getByRole("button", { name: "เมนูบัญชี" })).toBeFocused();
      await page.close();
    });

    test("on a long page scrolled down (sticky menu) it is still above everything, and Escape closes it", async () => {
      const page = await pageAt(width, height);
      await page.goto(`/clubs/${club.id}`);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      // The app frame is fixed ([C #69]): <main> is what scrolls, not the window.
      await page.addStyleTag({
        content: "main::after { content: ''; display: block; flex: none; height: 3000px; }",
      });
      await page.evaluate(() => {
        const main = document.querySelector("main");
        if (main) main.scrollTop = main.scrollHeight;
      });
      await expect
        .poll(() => page.evaluate(() => Math.round(document.querySelector("main")?.scrollTop ?? 0)))
        .toBeGreaterThan(1500);
      await openLogoutConfirm(page);
      await expectDialogOnTop(page);
      await page.keyboard.press("Escape");
      await expect(page.getByRole("dialog")).toHaveCount(0);
      await expect(page.getByRole("button", { name: "เมนูบัญชี" })).toBeFocused();
      await page.close();
    });
  });
}

test.describe("club page at 1280", () => {
  test("the confirmation is above the club page and the 💬 button", async () => {
    const page = await pageAt(1280, 720);
    await page.goto(`/clubs/${club.id}`);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await openLogoutConfirm(page);
    await expectDialogOnTop(page);
    // Points over the page content, the 💬 button (Layout D, [C #65]) and the top edge: the backdrop is what is hit.
    const covered = await page.evaluate(() =>
      [
        { x: 900, y: 300 },
        { x: 1230, y: 650 },
        { x: 640, y: 40 },
      ].map(({ x, y }) => {
        const top = document.elementFromPoint(x, y);
        return top !== null && top.closest("main, nav, [data-chat-launcher]") === null;
      }),
    );
    expect(covered, "the page content and the 💬 button are under the backdrop").toEqual([
      true,
      true,
      true,
    ]);
    await page.getByRole("button", { name: "ยกเลิก" }).click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await page.close();
  });
});

test.describe("phone 390", () => {
  test("the account sheet and its logout confirmation still work", async () => {
    const page = await pageAt(390, 844);
    await page.goto("/home");
    await page
      .getByRole("navigation", { name: "เมนูล่าง" })
      .getByRole("button", { name: /บัญชี/ })
      .click();
    await page.getByRole("menuitem", { name: /ออกจากระบบ/ }).click();
    const dialog = page.getByRole("dialog", { name: "ออกจากระบบไหม?" });
    await expect(dialog).toBeVisible();
    const hit = await topmostAtCenterOf(page, OPEN_DIALOG);
    expect(hit.inDialog).toBe(true);
    await page.getByRole("button", { name: "ยกเลิก" }).click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await page.close();
  });
});
