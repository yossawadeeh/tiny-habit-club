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

      test("club page: both tabs, the chat sheet, the check-in sheet and the calendar", async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto(`/clubs/${club.id}`);
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        await expectPhoneLayout(page);
        // Two tabs only: Chat is the 💬 button's sheet ([C #65]).
        await expect(page.getByRole("tab")).toHaveCount(2);
        await page.getByRole("tab", { name: /Activity/ }).click();
        await expect(page.getByRole("list", { name: "รายการ Activity" })).toBeVisible();
        await expectPhoneLayout(page);
        await page.getByRole("button", { name: /^เปิดแชท/ }).click();
        const sheet = page.getByRole("dialog", { name: "💬 Chat" });
        await expect(sheet).toBeVisible();
        await expect(page.getByLabel("พิมพ์ข้อความ")).toBeFocused();
        // The whole screen, over the bottom menu.
        const s = await sheet.boundingBox();
        expect(s).toEqual({ x: 0, y: 0, width, height: 800 });
        await expectPhoneLayout(page);
        await sheet.getByRole("button", { name: "ปิดแชท" }).click();
        await expect(sheet).toBeHidden();
        await page.getByRole("tab", { name: /วันนี้/ }).click();
        await page.getByRole("button", { name: /Check-in วันนี้/ }).click();
        await expect(page.getByRole("dialog")).toBeVisible();
        await expectPhoneLayout(page);
        await page.close();
      });

      test("the check-in button is pinned above the bottom menu, and the 💬 button above it", async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 800 });
        await page.goto(`/clubs/${club.id}`);
        await expect(page.getByText("ยาวที่สุดใน Club")).toBeVisible();
        const button = page.getByRole("button", { name: /Check-in วันนี้/ });
        const nav = page.getByRole("navigation", { name: "เมนูล่าง" });
        const chat = page.getByRole("button", { name: /^เปิดแชท/ });
        await expect(button).toBeVisible();
        // Pinned: still in view and above the bottom menu after scrolling to the end.
        await page.evaluate(() => {
          window.scrollTo(0, document.documentElement.scrollHeight);
        });
        const b = await button.boundingBox();
        const n = await nav.boundingBox();
        const c = await chat.boundingBox();
        if (!b || !n || !c) throw new Error("no box");
        expect(b.y + b.height).toBeLessThanOrEqual(n.y + 1);
        expect(b.y).toBeGreaterThan(400);
        expect(b.width).toBeGreaterThan(width - 40);
        expect(b.height).toBeGreaterThanOrEqual(56);
        // The 💬 button (56px, 16px from the right) does not cover the pinned button ([C #65]).
        expect(c.width).toBeCloseTo(56, 0);
        expect(width - (c.x + c.width)).toBeCloseTo(16, 0);
        expect(c.y + c.height).toBeLessThanOrEqual(b.y - 8);
        // The last card is hidden behind neither.
        const last = await page.getByText("ยาวที่สุดใน Club").boundingBox();
        if (!last) throw new Error("no streak card");
        expect(last.y + last.height).toBeLessThanOrEqual(c.y);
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
        // The 💬 button drops to just above the bottom menu.
        const c = await page.getByRole("button", { name: /^เปิดแชท/ }).boundingBox();
        const n = await page.getByRole("navigation", { name: "เมนูล่าง" }).boundingBox();
        if (!c || !n) throw new Error("no box");
        expect(n.y - (c.y + c.height)).toBeCloseTo(16, 0);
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

  // Layout D (task 065, PRD 7.2, [C #65]): from 1200px one 3-column grid, row 1 today |
  // streak | goal at one fixed height, row 2 my calendar | Activity across 2 columns, as
  // tall as each other. No Chat on the page: a 💬 button opens it in a popup.
  const SECTIONS = {
    today: "#today-card-title",
    goal: "#goal-box-title",
    calendar: "#my-calendar-title",
    streak: "#streak-card-title",
    activity: "#activity-title",
  } as const;
  interface Box {
    x: number;
    y: number;
    w: number;
    h: number;
  }

  /** The bounding boxes of the club page's five cards, once the data is in. */
  async function cardBoxes(page: Page) {
    await page.goto(`/clubs/${club.id}`);
    await expect(page.locator(SECTIONS.streak)).toBeVisible();
    await expect(page.locator(SECTIONS.activity)).toBeVisible();
    await settled(page);
    const boxes = {} as Record<keyof typeof SECTIONS, Box>;
    for (const [name, heading] of Object.entries(SECTIONS)) {
      const box = await page.locator(`section:has(${heading})`).boundingBox();
      if (!box) throw new Error(`no box for ${name}`);
      boxes[name as keyof typeof SECTIONS] = { x: box.x, y: box.y, w: box.width, h: box.height };
    }
    return boxes;
  }

  /** Row 1 is 340px tall ([C #72]) and nothing in its three cards is cut off or leaks out of them. */
  async function expectRowOneFits(page: Page, b: Awaited<ReturnType<typeof cardBoxes>>) {
    for (const card of [b.today, b.streak, b.goal]) expect(card.h).toBeCloseTo(340, 0);
    for (const id of ["#today-card-title", "#streak-card-title", "#goal-box-title"]) {
      const section = page.locator(`section:has(${id})`);
      // What would not fit shows up as overflow of the card (lists scroll inside their own box).
      const o = await section.evaluate((el) => ({
        over: el.scrollHeight - el.clientHeight,
        overW: el.scrollWidth - el.clientWidth,
        // every visible descendant that is not inside a scrolling list ends inside the card
        leaks: [...el.querySelectorAll("*")]
          .filter((c) => {
            const r = c.getBoundingClientRect();
            if (r.width === 0 || r.height === 0) return false;
            for (let p = c.parentElement; p && p !== el; p = p.parentElement) {
              if (/(auto|scroll)/.test(getComputedStyle(p).overflowY)) return false;
            }
            return r.bottom > el.getBoundingClientRect().bottom + 0.5;
          })
          .map((c) => c.tagName.toLowerCase()),
      }));
      expect(o.leaks, `${id} content outside the card`).toEqual([]);
      expect(o.over, `${id} content taller than the card`).toBeLessThanOrEqual(0);
      expect(o.overW, `${id} content wider than the card`).toBeLessThanOrEqual(0);
    }
  }

  for (const width of [1200, 1280, 1440]) {
    test(`desktop (${String(width)} px): 3 columns, equal rows, Chat behind the 💬 button`, async () => {
      const page = await owner.newPage();
      await page.setViewportSize({ width, height: 900 });
      const b = await cardBoxes(page);
      await expectRowOneFits(page, b);
      // Row 1: today | streak | goal, the same top and height, side by side.
      for (const card of [b.streak, b.goal]) {
        expect(Math.abs(card.y - b.today.y)).toBeLessThan(1);
        expect(Math.abs(card.h - b.today.h)).toBeLessThan(1);
        expect(Math.abs(card.w - b.today.w)).toBeLessThan(1);
      }
      expect(b.streak.x).toBeGreaterThan(b.today.x + b.today.w);
      expect(b.goal.x).toBeGreaterThan(b.streak.x + b.streak.w);
      // Row 2: my calendar under today, Activity across streak and goal, as tall as it.
      expect(b.calendar.y).toBeGreaterThan(b.today.y + b.today.h);
      expect(b.calendar.x).toBeCloseTo(b.today.x, 0);
      expect(b.calendar.w).toBeCloseTo(b.today.w, 0);
      expect(Math.abs(b.activity.y - b.calendar.y)).toBeLessThan(1);
      expect(Math.abs(b.activity.h - b.calendar.h)).toBeLessThan(1);
      expect(b.activity.x).toBeCloseTo(b.streak.x, 0);
      expect(b.activity.x + b.activity.w).toBeCloseTo(b.goal.x + b.goal.w, 0);
      // No Chat on the page; the button is 60px, 40px from the corner.
      await expect(page.getByRole("heading", { name: "💬 Chat" })).toBeHidden();
      const fab = await page.getByRole("button", { name: /^เปิดแชท/ }).boundingBox();
      if (!fab) throw new Error("no chat button");
      expect(fab.width).toBeCloseTo(60, 0);
      expect(width - (fab.x + fab.width)).toBeCloseTo(40, 0);
      expect(900 - (fab.y + fab.height)).toBeCloseTo(40, 0);
      const m = await measure(page, MIN_TOUCH);
      expect(m.scrollWidth).toBeLessThanOrEqual(m.innerWidth);
      // The goal box's header has no target ([C #65]): "ทุกวัน" is under the club's name.
      await expect(page.locator("section:has(#goal-box-title)").getByText(/ทุกวัน/)).toHaveCount(0);
      await expect(page.getByText("🎯 ทุกวัน")).toBeVisible();
      await page.close();
    });
  }

  test("desktop (1280 px): the chat opens as a 380x520 box left of the button, the page stays usable", async () => {
    const page = await owner.newPage();
    await page.setViewportSize({ width: 1280, height: 900 });
    await cardBoxes(page);
    const fab = page.getByRole("button", { name: /^เปิดแชท/ });
    await fab.click();
    const popup = page.getByRole("dialog", { name: "💬 Chat" });
    await expect(popup).toBeVisible();
    await expect(page.getByLabel("พิมพ์ข้อความ")).toBeFocused();
    const p = await popup.boundingBox();
    const f = await fab.boundingBox();
    if (!p || !f) throw new Error("no box");
    expect(p.width).toBeCloseTo(380, 0);
    expect(p.height).toBeCloseTo(520, 0);
    expect(p.x + p.width).toBeLessThanOrEqual(f.x);
    expect(p.y + p.height).toBeCloseTo(f.y + f.height, 0);
    // Fixed to the window, not the app frame ([C #69]: <main> scrolls): after
    // scrolling the content to its end the button and the box have not moved.
    expect(f.x + f.width).toBeCloseTo(1280 - 40, 0);
    expect(f.y + f.height).toBeCloseTo(900 - 40, 0);
    await page.locator("main").evaluate((main) => {
      main.scrollTop = main.scrollHeight;
    });
    await expect.poll(() => page.locator("main").evaluate((m) => m.scrollTop)).toBeGreaterThan(0);
    expect(await fab.boundingBox()).toEqual(f);
    expect(await popup.boundingBox()).toEqual(p);
    // Not modal: the tabs of the page behind still work.
    await page
      .getByRole("link", { name: /หน้าแรก/ })
      .first()
      .focus();
    await expect(page.getByRole("link", { name: /หน้าแรก/ }).first()).toBeFocused();
    await fab.click();
    await expect(popup).toBeHidden();
    await page.close();
  });

  for (const width of [1199, 1024, 768]) {
    test(`below 1200px (${String(width)} px): the stack as before, no Chat card, the 💬 button`, async () => {
      const page = await owner.newPage();
      await page.setViewportSize({ width, height: 900 });
      const b = await cardBoxes(page);
      // Activity under the cards, full width; the card pairs as before.
      expect(Math.abs(b.today.y - b.goal.y)).toBeLessThan(2);
      for (const card of [b.today, b.goal, b.calendar, b.streak]) {
        expect(b.activity.y).toBeGreaterThanOrEqual(card.y + card.h - 1);
      }
      expect(b.activity.x).toBeCloseTo(b.today.x, 0);
      await expect(page.getByRole("heading", { name: "💬 Chat" })).toBeHidden();
      await expect(page.getByRole("button", { name: /^เปิดแชท/ })).toBeVisible();
      const m = await measure(page, MIN_TOUCH);
      expect(m.scrollWidth).toBeLessThanOrEqual(m.innerWidth);
      await page.close();
    });
  }

  for (const width of [1200, 1280, 1440]) {
    for (const total of [6, 30]) {
      test(`desktop (${String(width)} px), ${String(total)} members: row 1 stays 340px and its cards fit`, async () => {
        const page = await owner.newPage();
        await page.setViewportSize({ width, height: 900 });
        await page.route(`**/api/clubs/${club.id}/progress`, async (route) => {
          const res = await route.fetch();
          const body = (await res.json()) as { data: { item: ManyProgress } };
          body.data.item = withMembers(body.data.item, total);
          await route.fulfill({ response: res, json: body });
        });
        await expectRowOneFits(page, await cardBoxes(page));
        await page.close();
      });
    }
  }

  test("desktop (1200 px), 30-character names and a 100-week streak: the Streak card still fits in 340px", async () => {
    const page = await owner.newPage();
    await page.setViewportSize({ width: 1200, height: 900 });
    const name = "สมชายสมหญิงนามสกุลยาวมากๆๆๆๆๆ"; // 30 characters, the limit
    await page.route(`**/api/clubs/${club.id}/progress`, async (route) => {
      const res = await route.fetch();
      const body = (await res.json()) as { data: { item: LongNameProgress } };
      const p = body.data.item;
      const mine = p.members.find((m) => m.member.isMe);
      if (!mine) throw new Error("not a member");
      Object.assign(mine.progress.streak, { current: 100, longest: 100, goalType: "weekly" });
      Object.assign(mine.progress, { goalType: "weekly", count: 12, target: 14 });
      p.longestStreak = {
        member: { id: "x", displayName: name, avatarUrl: null, isMe: false },
        longest: 100,
        goalType: "weekly",
      };
      await route.fulfill({ response: res, json: body });
    });
    await expectRowOneFits(page, await cardBoxes(page));
    await page.close();
  });

  test("desktop (1280 px), 30 members: today and goal scroll inside, 'ยังไม่ทำ' is one row with +N", async () => {
    const page = await owner.newPage();
    await page.setViewportSize({ width: 1280, height: 900 });
    // 30 members (US-7.1 AC5) without 30 accounts: the club's real progress, with
    // more of its members added on the way to the page.
    await page.route(`**/api/clubs/${club.id}/progress`, async (route) => {
      const res = await route.fetch();
      const body = (await res.json()) as { data: { item: ManyProgress } };
      body.data.item = withMembers(body.data.item, 30);
      await route.fulfill({ response: res, json: body });
    });
    const b = await cardBoxes(page);
    await expectRowOneFits(page, b);
    for (const card of [b.streak, b.goal]) {
      expect(Math.abs(card.h - b.today.h)).toBeLessThan(1);
    }
    const scrolls = async (name: string | RegExp) =>
      page.getByRole("list", { name }).evaluate((el) => ({
        scrolls: el.scrollHeight > el.clientHeight + 1,
        overflowY: getComputedStyle(el).overflowY,
      }));
    expect(await scrolls("รายชื่อคนที่ทำแล้ววันนี้")).toEqual({ scrolls: true, overflowY: "auto" });
    expect(await scrolls(/^ความคืบหน้า.+ของสมาชิก$/)).toEqual({
      scrolls: true,
      overflowY: "auto",
    });
    // The titles stay in the card, "ยังไม่ทำ" stays at its bottom, one row and "+N".
    const today = page.locator("section:has(#today-card-title)");
    const strip = page.getByRole("list", { name: "รายชื่อคนที่ยังไม่ทำวันนี้" });
    const s = await strip.boundingBox();
    if (!s) throw new Error("no strip");
    expect(s.y + s.height).toBeLessThanOrEqual(b.today.y + b.today.h);
    expect(s.height).toBeLessThan(40);
    await expect(today.getByRole("img", { name: /^และอีก \d+ คน$/ })).toBeVisible();
    await page.close();
  });
});

/** What the long-names test changes in the progress the club page loads. */
interface LongNameProgress {
  members: {
    member: { isMe: boolean };
    progress: { streak: object; goalType: string; count: number; target: number };
  }[];
  longestStreak: unknown;
}

/** The progress the club page loads, as much of it as the many-members test changes. */
interface ManyProgress {
  memberCount: number;
  checkedIn: { member: { id: string; displayName: string }; checkIn: unknown; overGoal: boolean }[];
  notCheckedIn: { id: string; displayName: string }[];
  members: { member: { id: string; displayName: string }; progress: unknown }[];
}

/** The same club with `total` members: half more done today, half not. */
function withMembers(p: ManyProgress, total: number): ManyProgress {
  const extra = total - p.memberCount;
  const people = Array.from({ length: extra }, (_, i) => ({
    id: `00000000-0000-4000-8000-${String(i).padStart(12, "0")}`,
    displayName: `เพื่อน ${String(i + 1)}`,
    avatarUrl: null,
    isMe: false,
  }));
  const done = people.slice(0, Math.floor(extra / 2));
  const notDone = people.slice(done.length);
  const sample = p.members[0];
  const doneSample = p.checkedIn[0];
  return {
    ...p,
    memberCount: total,
    checkedIn: [
      ...p.checkedIn,
      ...done.map((member) => ({ ...doneSample, member, overGoal: false })),
    ],
    notCheckedIn: [...p.notCheckedIn, ...notDone],
    members: [...p.members, ...people.map((member) => ({ member, progress: sample.progress }))],
  };
}
