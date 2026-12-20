import { expect, test, type BrowserContext, type Page } from "@playwright/test";
import {
  ACCOUNTS,
  checkIn,
  createClub,
  deleteE2EClubs,
  joinClub,
  signedInContext,
  type E2EClub,
} from "./helpers";

// Responsive (task 045, PRD 7.2): the layout, not real-time, needs a real browser.
// At phone widths no page scrolls sideways, every button / tap target is at least
// 44x44 px and no text is under 14 px; the club page pins its check-in button;
// the left menu collapses to icons on a tablet.

const MIN_TOUCH = 44;
const PHONES = [360, 390];

interface Offender {
  what: string;
  w: number;
  h: number;
}

interface Measure {
  scrollWidth: number;
  innerWidth: number;
  smallTargets: Offender[];
  smallText: { size: number; text: string }[];
}

/** What breaks PRD 7.2 on the page as it is now (measured in the browser). */
async function measure(page: Page, minTouch: number): Promise<Measure> {
  return page.evaluate((min) => {
    const visible = (el: Element) => {
      const r = el.getBoundingClientRect();
      const s = getComputedStyle(el);
      return r.width > 0 && r.height > 0 && s.visibility !== "hidden" && s.display !== "none";
    };
    const describe = (el: Element) => {
      const text = (el.getAttribute("aria-label") ?? el.textContent).trim().replace(/\s+/g, " ");
      return `${el.tagName.toLowerCase()} "${text.slice(0, 40)}"`;
    };
    const smallTargets: { what: string; w: number; h: number }[] = [];
    const targets = document.querySelectorAll(
      "a[href], button, input:not([type=hidden]), select, textarea, [role=button], [role=tab], [role=menuitem], [role=menuitemradio]",
    );
    for (const el of targets) {
      // A visually hidden input (a file picker): its label is what is tapped.
      const hidden = el instanceof HTMLInputElement && el.getBoundingClientRect().width < 5;
      // (one with no label is opened by a button, which is measured itself)
      const box = hidden ? el.labels?.[0] : el;
      if (!box || !visible(box)) continue;
      // A link inside a sentence is text, not a button (PRD 7.2: "ลิงก์ที่หน้าตาเป็นปุ่ม").
      if (box instanceof HTMLAnchorElement && getComputedStyle(box).display === "inline") continue;
      const r = box.getBoundingClientRect();
      if (r.width < min - 0.5 || r.height < min - 0.5) {
        smallTargets.push({ what: describe(box), w: Math.round(r.width), h: Math.round(r.height) });
      }
    }
    const smallText: { size: number; text: string }[] = [];
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    for (let n = walker.nextNode(); n; n = walker.nextNode()) {
      const text = (n.textContent ?? "").trim();
      const parent = n.parentElement;
      // Only letters count: a lone emoji, number or "/" is an icon or a figure.
      if (!parent || !/[\p{L}]/u.test(text) || !visible(parent)) continue;
      const size = parseFloat(getComputedStyle(parent).fontSize);
      if (size < 14) smallText.push({ size, text: text.slice(0, 30) });
    }
    return {
      scrollWidth: document.documentElement.scrollWidth,
      innerWidth: window.innerWidth,
      smallTargets,
      smallText,
    };
  }, minTouch);
}

/** Data loaded (no skeleton or busy region left) and fonts ready, so the measure is of the real page. */
async function settled(page: Page): Promise<void> {
  await expect(page.locator('[aria-busy="true"]')).toHaveCount(0);
  await page.evaluate(() => document.fonts.ready);
}

/** The computed font size of the first calendar day number, in px. */
async function dayNumberSize(page: Page): Promise<number> {
  return page
    .locator("[data-date]")
    .first()
    .locator("span")
    .first()
    .evaluate((el) => parseFloat(getComputedStyle(el).fontSize));
}

async function expectPhoneLayout(page: Page): Promise<void> {
  await settled(page);
  const m = await measure(page, MIN_TOUCH);
  expect(m.scrollWidth, "page scrolls sideways").toBeLessThanOrEqual(m.innerWidth);
  expect(m.smallTargets, "tap targets under 44x44").toEqual([]);
  expect(m.smallText, "text under 14px").toEqual([]);
}

test.describe("responsive (PRD 7.2)", () => {
  let owner: BrowserContext;
  let member: BrowserContext;
  let club: E2EClub;

  test.beforeAll(async ({ browser }) => {
    // Not ACCOUNTS.owner: the other specs already use up its 10 new clubs a day.
    owner = await signedInContext(browser, ACCOUNTS.friend);
    member = await signedInContext(browser, ACCOUNTS.member);
    club = await createClub(owner.request);
    await joinClub(member.request, club);
    await checkIn(member.request, club, "วิ่งเช้า " + "ยาวมากๆ".repeat(12));
  });

  test.afterAll(async () => {
    await deleteE2EClubs(owner.request);
    await owner.close();
    await member.close();
  });

  for (const width of PHONES) {
    test.describe(`${String(width)} px`, () => {
      test.use({ viewport: { width, height: 800 }, hasTouch: true });

      test("signed-out pages: no sideways scroll, 44 px targets, 14 px text", async ({ page }) => {
        for (const path of ["/", "/login", "/register"]) {
          await page.goto(path);
          await expectPhoneLayout(page);
        }
        await page.goto(`/join/${club.inviteToken}`);
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        await expectPhoneLayout(page);
      });

      test("signed-in pages", async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 800 });
        for (const path of [
          "/home",
          "/clubs/new",
          "/account",
          "/account/profile",
          "/account/password",
          "/account/join",
          `/clubs/${club.id}/settings`,
        ]) {
          await page.goto(path);
          await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
          await expectPhoneLayout(page);
        }
        await page.close();
      });

      test("club page: every tab, the check-in sheet and the calendar", async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto(`/clubs/${club.id}`);
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        await expectPhoneLayout(page);
        await page.getByRole("tab", { name: /Activity/ }).click();
        await expect(page.getByRole("list", { name: "รายการ Activity" })).toBeVisible();
        await expectPhoneLayout(page);
        await page.getByRole("tab", { name: /Chat/ }).click();
        await expect(page.getByLabel("พิมพ์ข้อความ")).toBeVisible();
        await expectPhoneLayout(page);
        await page.getByRole("tab", { name: /วันนี้/ }).click();
        await page.getByRole("button", { name: /Check-in วันนี้/ }).click();
        await expect(page.getByRole("dialog")).toBeVisible();
        await expectPhoneLayout(page);
        await page.close();
      });

      test("the check-in button is pinned above the bottom menu, except on Chat", async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto(`/clubs/${club.id}`);
        await expect(page.getByText("ยาวที่สุดใน Club")).toBeVisible();
        const button = page.getByRole("button", { name: /Check-in วันนี้/ });
        const nav = page.getByRole("navigation", { name: "เมนูล่าง" });
        await expect(button).toBeVisible();
        // Pinned: still in view and above the bottom menu after scrolling to the end.
        await page.evaluate(() => {
          window.scrollTo(0, document.documentElement.scrollHeight);
        });
        const b = await button.boundingBox();
        const n = await nav.boundingBox();
        if (!b || !n) throw new Error("no box");
        expect(b.y + b.height).toBeLessThanOrEqual(n.y + 1);
        expect(b.y).toBeGreaterThan(400);
        expect(b.width).toBeGreaterThan(width - 40);
        expect(b.height).toBeGreaterThanOrEqual(56);
        // The last card is not hidden behind it.
        const last = await page.getByText("ยาวที่สุดใน Club").boundingBox();
        if (!last) throw new Error("no streak card");
        expect(last.y + last.height).toBeLessThanOrEqual(b.y);
        // On Chat the composer takes the bottom: the pinned button steps aside.
        await page.getByRole("tab", { name: /Chat/ }).click();
        await expect(button).toBeHidden();
        await expect(page.getByLabel("พิมพ์ข้อความ")).toBeInViewport();
        await page.close();
      });

      test("the calendar scrolls sideways inside its box, not the page", async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto(`/clubs/${club.id}`);
        const day = page.locator("[data-date]").first();
        await expect(day).toBeVisible();
        await settled(page);
        const box = await day.boundingBox();
        expect(box?.width).toBeGreaterThanOrEqual(MIN_TOUCH - 0.5);
        // The day numbers are 14px on a phone (text-note), not the default 16px of a dropped class.
        expect(await dayNumberSize(page)).toBe(14);
        const scroll = page.locator("[data-calendar-scroll]");
        const sizes = await scroll.evaluate((el) => ({
          scrollWidth: el.scrollWidth,
          clientWidth: el.clientWidth,
          overflowX: getComputedStyle(el).overflowX,
        }));
        expect(sizes.overflowX).toBe("auto");
        // 7 days of 44px do not fit a 360px phone: the box scrolls (a 390px phone fits them).
        if (width === 360) expect(sizes.scrollWidth).toBeGreaterThan(sizes.clientWidth);
        else expect(sizes.scrollWidth).toBeLessThanOrEqual(sizes.clientWidth);
        const m = await measure(page, MIN_TOUCH);
        expect(m.scrollWidth).toBeLessThanOrEqual(m.innerWidth);
        await page.close();
      });

      test("after checking in, the chip stays in the header: nothing is pinned", async () => {
        const page = await member.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto(`/clubs/${club.id}`);
        const chip = page.getByRole("button", { name: /ทำแล้ว เมื่อ/ });
        await expect(chip).toBeVisible();
        await expect(page.getByRole("button", { name: /Check-in วันนี้/ })).toHaveCount(0);
        const positions = await chip.evaluate((el) => ({
          self: getComputedStyle(el).position,
          parent: getComputedStyle(el.parentElement ?? el).position,
        }));
        expect(positions.parent).not.toBe("fixed");
        expect(positions.self).not.toBe("fixed");
        // In the header (at the top of the page), not at the bottom of the screen.
        const box = await chip.boundingBox();
        expect(box?.y).toBeLessThan(400);
        expect(box?.width).toBeLessThan(width - 40);
        await expectPhoneLayout(page);
        await page.close();
      });

      test("the account button opens a bottom sheet", async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto("/home");
        await page.getByRole("navigation", { name: "เมนูล่าง" }).getByText("บัญชี").click();
        const sheet = page.getByRole("dialog");
        await expect(sheet).toBeVisible();
        await expect(page).toHaveURL(/\/home$/);
        const box = await sheet.boundingBox();
        if (!box) throw new Error("no box");
        expect(box.y + box.height).toBeGreaterThanOrEqual(800 - 1);
        await expect(sheet.getByRole("menuitem", { name: /โปรไฟล์ของฉัน/ })).toBeVisible();
        await expectPhoneLayout(page);
        await page.keyboard.press("Escape");
        await expect(sheet).toBeHidden();
        await page.close();
      });
    });
  }

  test("tablet (768 px): the left menu shows icons only, the club page has two columns", async () => {
    const page = await owner.newPage();
    await page.setViewportSize({ width: 768, height: 900 });
    await page.goto(`/clubs/${club.id}`);
    const menu = page.getByRole("navigation", { name: "เมนูหลัก" });
    await expect(menu).toBeVisible();
    const box = await menu.boundingBox();
    expect(box?.width).toBeLessThan(110);
    // The links keep their names for screen readers.
    await expect(menu.getByRole("link", { name: /หน้าแรก/ })).toBeVisible();
    await expect(menu.getByRole("link", { name: /สร้าง Club ใหม่/ })).toBeVisible();
    await expect(menu.getByRole("button", { name: "เมนูบัญชี" })).toBeVisible();
    // Cards: two to a row (once the data is in, not while the skeletons are).
    await expect(page.getByRole("heading", { name: /เป้าสัปดาห์นี้|เป้า/ }).first()).toBeVisible();
    await settled(page);
    const cards = await page.locator("section[aria-labelledby]").evaluateAll((els) =>
      els
        .map((el) => el.getBoundingClientRect())
        .filter((r) => r.width > 200 && r.top > 0)
        .slice(0, 2)
        .map((r) => Math.round(r.top)),
    );
    expect(cards).toHaveLength(2);
    expect(new Set(cards).size).toBe(1);
    // text-note is 13px from md up
    expect(await dayNumberSize(page)).toBe(13);
    const m = await measure(page, MIN_TOUCH);
    expect(m.scrollWidth).toBeLessThanOrEqual(m.innerWidth);
    expect(m.smallTargets).toEqual([]);
    await page.close();
  });

  test("desktop (1280 px): the full left menu, no sideways scroll", async () => {
    const page = await owner.newPage();
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto(`/clubs/${club.id}`);
    const menu = page.getByRole("navigation", { name: "เมนูหลัก" });
    const box = await menu.boundingBox();
    expect(box?.width).toBeGreaterThan(200);
    await expect(menu.getByText("CLUB ของฉัน")).toBeVisible();
    await settled(page);
    expect(await dayNumberSize(page)).toBe(13);
    const m = await measure(page, MIN_TOUCH);
    expect(m.scrollWidth).toBeLessThanOrEqual(m.innerWidth);
    await page.close();
  });

  // Layout B (task 057, PRD 7.2, [C #57]): from 1200px the club page has the cards in pairs and
  // Activity on the left and Chat as a 340px rail on the right; below it, one column as before.
  const SECTIONS = {
    today: "#today-card-title",
    goal: "#goal-box-title",
    calendar: "#my-calendar-title",
    streak: "#streak-card-title",
    activity: "#activity-title",
    chat: "#chat-title",
  } as const;

  /** The bounding boxes of the club page's six cards, once the data is in. */
  async function cardBoxes(page: Page) {
    await page.goto(`/clubs/${club.id}`);
    await expect(page.locator(SECTIONS.chat)).toBeVisible();
    await expect(page.locator(SECTIONS.streak)).toBeVisible();
    await expect(page.locator(SECTIONS.activity)).toBeVisible();
    await settled(page);
    const boxes = {} as Record<
      keyof typeof SECTIONS,
      { x: number; y: number; w: number; h: number }
    >;
    for (const [name, heading] of Object.entries(SECTIONS)) {
      const box = await page.locator(`section:has(${heading})`).boundingBox();
      if (!box) throw new Error(`no box for ${name}`);
      boxes[name as keyof typeof SECTIONS] = { x: box.x, y: box.y, w: box.width, h: box.height };
    }
    return boxes;
  }

  for (const width of [1280, 1440]) {
    test(`desktop (${String(width)} px): cards in pairs on the left, Chat is a rail on the right`, async () => {
      const page = await owner.newPage();
      await page.setViewportSize({ width, height: 900 });
      const b = await cardBoxes(page);
      // Today | Goal share a row, then Calendar | Streak: no card is left alone.
      expect(Math.abs(b.today.y - b.goal.y)).toBeLessThan(2);
      expect(Math.abs(b.calendar.y - b.streak.y)).toBeLessThan(2);
      expect(b.goal.x).toBeGreaterThan(b.today.x + b.today.w - 1);
      expect(b.streak.x).toBeGreaterThan(b.calendar.x + b.calendar.w - 1);
      expect(b.calendar.y).toBeGreaterThanOrEqual(b.today.y + b.today.h - 1);
      // Activity under the cards, in the left column.
      expect(b.activity.y).toBeGreaterThanOrEqual(b.calendar.y + b.calendar.h - 1);
      expect(b.activity.x).toBeCloseTo(b.today.x, 0);
      // Chat is a 340px rail to the right of all of them, starting at the top.
      expect(b.chat.w).toBeCloseTo(340, 0);
      for (const left of [b.today, b.goal, b.calendar, b.streak, b.activity]) {
        expect(left.x + left.w).toBeLessThanOrEqual(b.chat.x + 1);
      }
      expect(Math.abs(b.chat.y - b.today.y)).toBeLessThan(2);
      // It is as tall as the screen at most, and does not push the page sideways.
      expect(b.chat.h).toBeLessThanOrEqual(900);
      const m = await measure(page, MIN_TOUCH);
      expect(m.scrollWidth).toBeLessThanOrEqual(m.innerWidth);
      // The today card has no goal chip any more (the goal box has it).
      await expect(page.locator("section:has(#today-card-title)").getByText(/ถึงเป้า/)).toHaveCount(
        0,
      );
      await expect(page.locator(SECTIONS.goal)).toBeVisible();
      await page.close();
    });
  }

  test("desktop edge (1200 px): the rail starts, the left column is too narrow for pairs and stacks", async () => {
    const page = await owner.newPage();
    await page.setViewportSize({ width: 1200, height: 900 });
    const b = await cardBoxes(page);
    // 1200px is the first desktop width: Chat is the 340px rail on the right ...
    expect(b.chat.w).toBeCloseTo(340, 0);
    expect(Math.abs(b.chat.y - b.today.y)).toBeLessThan(2);
    // ... and the left column (about 494px) is under two 260px cards, so they stack, none cut off.
    for (const left of [b.today, b.goal, b.calendar, b.streak, b.activity]) {
      expect(left.x + left.w).toBeLessThanOrEqual(b.chat.x + 1);
      expect(left.x).toBeCloseTo(b.today.x, 0);
    }
    expect(b.goal.y).toBeGreaterThanOrEqual(b.today.y + b.today.h - 1);
    expect(b.calendar.y).toBeGreaterThanOrEqual(b.goal.y + b.goal.h - 1);
    expect(b.streak.y).toBeGreaterThanOrEqual(b.calendar.y + b.calendar.h - 1);
    const m = await measure(page, MIN_TOUCH);
    expect(m.scrollWidth).toBeLessThanOrEqual(m.innerWidth);
    await page.close();
  });

  for (const width of [1199, 1024, 768]) {
    test(`below 1200px (${String(width)} px): Chat is not a rail, everything is in one stack`, async () => {
      const page = await owner.newPage();
      await page.setViewportSize({ width, height: 900 });
      const b = await cardBoxes(page);
      // Chat sits under Activity at the same left edge, in a normal-width card.
      expect(b.chat.y).toBeGreaterThanOrEqual(b.activity.y + b.activity.h - 1);
      expect(b.chat.x).toBeCloseTo(b.activity.x, 0);
      expect(b.chat.w).toBeCloseTo(b.activity.w, 0);
      expect(b.chat.w).toBeGreaterThan(340);
      // Activity is as wide as the cards together; the card pairs are as before.
      expect(Math.abs(b.today.y - b.goal.y)).toBeLessThan(2);
      const m = await measure(page, MIN_TOUCH);
      expect(m.scrollWidth).toBeLessThanOrEqual(m.innerWidth);
      await page.close();
    });
  }
});
