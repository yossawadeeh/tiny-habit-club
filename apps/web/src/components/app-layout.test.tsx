// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AppRoutes } from "@/app";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";

const { getMock } = vi.hoisted(() => ({ getMock: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get: getMock, post: vi.fn() } }));

const me = { id: "u1", email: "mind@x.com", displayName: "มายด์", avatarUrl: null };

beforeEach(() => {
  getMock.mockImplementation((url: string) =>
    Promise.resolve({
      data: { apiVersion: "1.0.0", data: url === "/clubs" ? { items: [] } : { item: me } },
    }),
  );
});
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("signed-in layout", () => {
  it("has the desktop sidebar and the 3-button mobile bar", async () => {
    renderWithProviders(<AppRoutes />, { path: "/home" });
    expect(await screen.findByRole("navigation", { name: "เมนูหลัก" })).toBeTruthy();
    const bottom = screen.getByRole("navigation", { name: "เมนูล่าง" });
    // home and create are links; account is a button that opens the sheet
    expect(bottom.querySelectorAll("a")).toHaveLength(2);
    expect(within(bottom).getByRole("button", { name: /บัญชี/ })).toBeTruthy();
    expect(bottom.textContent).toContain("หน้าแรก");
    expect(bottom.textContent).toContain("สร้าง Club");
    expect(bottom.textContent).toContain("บัญชี");
  });

  it("marks the current page in the sidebar", async () => {
    renderWithProviders(<AppRoutes />, { path: "/home" });
    const sidebar = await screen.findByRole("navigation", { name: "เมนูหลัก" });
    expect(sidebar.querySelector('[aria-current="page"]')?.textContent).toContain("หน้าแรก");
  });
});

describe("app shell: the frame stays still, only the content scrolls (tasks 067, 069)", () => {
  async function shell() {
    renderWithProviders(<AppRoutes />, { path: "/home" });
    const nav = await screen.findByRole("navigation", { name: "เมนูหลัก" });
    const main = screen.getByRole("main");
    const frame = main.parentElement;
    const outer = frame?.parentElement;
    if (!frame || !outer) throw new Error("no frame");
    return { nav, main, frame, outer };
  }
  const has = (el: Element, c: string) => el.className.split(/\s+/).includes(c);

  it("fixes the grey canvas to the window from md up and keeps the phone as it was", async () => {
    const { outer } = await shell();
    expect(has(outer, "md:h-dvh")).toBe(true);
    expect(has(outer, "md:overflow-hidden")).toBe(true);
    // phone: the window scrolls
    expect(has(outer, "min-h-dvh")).toBe(true);
    expect(outer.className).not.toMatch(/(^|\s)(h-dvh|overflow-hidden)(\s|$)/);
    expect(has(outer, "md:px-6")).toBe(true);
    expect(has(outer, "md:py-9")).toBe(true);
  });

  it("makes the frame exactly the window minus the 36px grey margin top and bottom", async () => {
    const { frame } = await shell();
    expect(has(frame, "md:h-[calc(100dvh-72px)]")).toBe(true);
    expect(frame.className).not.toMatch(/md:min-h-\[calc/);
    expect(has(frame, "min-h-dvh")).toBe(true); // phone unchanged
    expect(has(frame, "md:rounded-frame")).toBe(true);
    expect(has(frame, "md:shadow-frame")).toBe(true);
  });

  it("scrolls only <main> from md up", async () => {
    const { main } = await shell();
    expect(has(main, "md:overflow-y-auto")).toBe(true);
    expect(has(main, "md:min-h-0")).toBe(true);
    // an absolute child (sr-only text) is contained and clipped by main, so the window never scrolls
    expect(has(main, "md:relative")).toBe(true);
    expect(has(main, "min-w-0")).toBe(true);
    expect(has(main, "pb-28")).toBe(true); // phone: room for the bottom bar
    expect(has(main, "md:pb-2.5")).toBe(true);
    // the phone window scrolls: main itself does not clip there
    expect(main.className).not.toMatch(/(^|\s)overflow-/);
  });

  it("fills the frame with the menu, no longer sticky, and does not clip the account menu", async () => {
    const { nav } = await shell();
    expect(nav.className).not.toMatch(/sticky/);
    expect(nav.className).not.toMatch(/md:top-/);
    expect(nav.className).not.toMatch(/100dvh/);
    expect(nav.className).toMatch(/\bmd:h-full\b|\bflex-1\b/);
    // the nav has no overflow, so the account menu that opens upward is not cut off
    expect(nav.className).not.toMatch(/overflow/);
    expect(nav.parentElement?.className).toContain("md:flex");
  });

  it("layers the menu above the content, so the account menu is not painted over by a lifted card", async () => {
    const { nav, main } = await shell();
    // a hovered card lifts (a transform = its own layer, painted after the menu in DOM order):
    // the menu needs its own layer above main; the shell itself must not add transforms
    expect(has(nav, "relative")).toBe(true);
    expect(has(nav, "z-20")).toBe(true);
    expect(main.className).not.toMatch(/(^|\s)(relative|z-)/);
    for (const el of [nav, main, main.parentElement, main.parentElement?.parentElement]) {
      expect(el?.className).not.toMatch(
        /transform|translate|will-change|filter|backdrop|scale-|rotate-/,
      );
    }
  });

  it("scrolls only the club list, so the create and account buttons never leave the sidebar", async () => {
    const { nav } = await shell();
    const label = within(nav).getByText("CLUB ของฉัน");
    const section = label.closest("div");
    const list = within(nav).getByTestId("sidebar-club-list");
    if (!section) throw new Error("no club section");
    expect(section.className).toMatch(/\bflex-1\b/);
    expect(section.className).toMatch(/\bmin-h-0\b/);
    expect(list.className).toMatch(/\boverflow-y-auto\b/);
    expect(list.className).toMatch(/\bflex-1\b/);
    expect(list.className).toMatch(/\bmin-h-0\b/);
    expect(list.className).not.toMatch(/max-h-\[/);

    const create = within(nav).getByRole("link", { name: /สร้าง Club ใหม่/ });
    const account = within(nav).getByRole("button", { name: "เมนูบัญชี" });
    const bottom = create.closest("div");
    if (!bottom) throw new Error("no bottom block");
    expect(bottom.contains(account)).toBe(true);
    expect(bottom.contains(list)).toBe(false);
    expect(bottom.className).toMatch(/\bshrink-0\b/);
  });

  it("puts the content back at the top when the page changes", async () => {
    const user = userEvent.setup();
    renderWithProviders(<AppRoutes />, { path: "/clubs/new" });
    const main = await screen.findByRole("main");
    main.scrollTop = 480;
    expect(main.scrollTop).toBe(480);
    const side = await screen.findByRole("navigation", { name: "เมนูหลัก" });
    await user.click(within(side).getByRole("link", { name: /หน้าแรก/ }));
    await screen.findByRole("heading", { level: 1 });
    expect(screen.getByRole("main")).toBe(main); // the same scrolling box is kept between pages
    expect(main.scrollTop).toBe(0);
  });
});

describe("logout confirmation sits above the whole page (task 068)", () => {
  async function openConfirm() {
    const user = userEvent.setup();
    const view = renderWithProviders(<AppRoutes />, { path: "/home" });
    const nav = await screen.findByRole("navigation", { name: "เมนูหลัก" });
    const account = within(nav).getByRole("button", { name: "เมนูบัญชี" });
    await user.click(account);
    await user.click(await screen.findByRole("menuitem", { name: /ออกจากระบบ/ }));
    const dialog = await screen.findByRole("dialog", { name: "ออกจากระบบไหม?" });
    return { user, view, nav, account, dialog };
  }

  it("is drawn in <body>, outside the sticky sidebar that would trap its z-index", async () => {
    const { nav, dialog } = await openConfirm();
    expect(nav.contains(dialog)).toBe(false);
    // the dim backdrop is a direct child of <body>, like every other Dialog
    expect(dialog.parentElement?.parentElement).toBe(document.body);
  });

  it("moves focus into the dialog and makes the rest of the page inert", async () => {
    const { view, dialog } = await openConfirm();
    expect(dialog.contains(document.activeElement)).toBe(true);
    expect(view.container.hasAttribute("inert")).toBe(true);
  });

  it("closes with Escape, gives the page back and returns focus to the account button", async () => {
    const { user, view, account } = await openConfirm();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(view.container.hasAttribute("inert")).toBe(false);
    expect(document.activeElement).toBe(account);
  });

  it("closes with Cancel and returns focus to the account button too", async () => {
    const { user, account, dialog } = await openConfirm();
    await user.click(within(dialog).getByRole("button", { name: "ยกเลิก" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(account);
  });

  it("keeps Tab inside the dialog", async () => {
    const { user, dialog } = await openConfirm();
    for (let i = 0; i < 6; i++) {
      await user.tab();
      expect(dialog.contains(document.activeElement)).toBe(true);
    }
  });
});

describe("account bottom sheet (PRD 7.2)", () => {
  it("opens from the bottom bar's account button without leaving the page", async () => {
    const user = userEvent.setup();
    renderWithProviders(<AppRoutes />, { path: "/home" });
    const bottom = await screen.findByRole("navigation", { name: "เมนูล่าง" });
    expect(screen.queryByRole("dialog")).toBeNull();
    await user.click(within(bottom).getByRole("button", { name: /บัญชี/ }));
    const sheet = await screen.findByRole("dialog", { name: "บัญชี" });
    expect(
      within(sheet)
        .getByRole("menuitem", { name: /โปรไฟล์ของฉัน/ })
        .getAttribute("href"),
    ).toBe("/account/profile");
    expect(within(sheet).getByRole("menuitem", { name: /เปลี่ยนรหัสผ่าน/ })).toBeTruthy();
    expect(
      within(sheet).getByRole("menuitem", { name: "🔗 เข้าร่วม Club" }).getAttribute("href"),
    ).toBe("/account/join");
    expect(within(sheet).getByText("mind@x.com")).toBeTruthy();
    // still on Home
    expect(screen.getByRole("navigation", { name: "เมนูหลัก" })).toBeTruthy();
  });

  it("closes with Escape and when a menu link is chosen", async () => {
    const user = userEvent.setup();
    renderWithProviders(<AppRoutes />, { path: "/home" });
    const bottom = await screen.findByRole("navigation", { name: "เมนูล่าง" });
    const open = within(bottom).getByRole("button", { name: /บัญชี/ });
    await user.click(open);
    await screen.findByRole("dialog", { name: "บัญชี" });
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    await user.click(open);
    await user.click(await screen.findByRole("menuitem", { name: /โปรไฟล์ของฉัน/ }));
    expect(screen.queryByRole("dialog", { name: "บัญชี" })).toBeNull();
  });

  it("asks before logging out, and Cancel closes the whole sheet", async () => {
    const user = userEvent.setup();
    renderWithProviders(<AppRoutes />, { path: "/home" });
    const bottom = await screen.findByRole("navigation", { name: "เมนูล่าง" });
    await user.click(within(bottom).getByRole("button", { name: /บัญชี/ }));
    await user.click(await screen.findByRole("menuitem", { name: /ออกจากระบบ/ }));
    expect(await screen.findByRole("dialog", { name: /ออกจากระบบไหม/ })).toBeTruthy();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("temporary password (US-12.1 AC4)", () => {
  it("does not load the club list while a new password must be set", async () => {
    getMock.mockImplementation(() =>
      Promise.resolve({
        data: { apiVersion: "1.0.0", data: { item: { ...me, mustChangePassword: true } } },
      }),
    );
    renderWithProviders(<AppRoutes />, { path: "/home" });
    expect(await screen.findByRole("heading", { name: "🔑 ตั้งรหัสผ่านใหม่" })).toBeTruthy();
    expect(getMock.mock.calls.map(([url]) => url as string)).not.toContain("/clubs");
  });
});

describe("public pages", () => {
  it("renders login without the app navigation", async () => {
    getMock.mockRejectedValue(makeApiError(401, "UNAUTHENTICATED", "x"));
    renderWithProviders(<AppRoutes />, { path: "/login" });
    expect(await screen.findByRole("heading", { name: "เข้าสู่ระบบ" })).toBeTruthy();
    expect(screen.queryByRole("navigation", { name: "เมนูหลัก" })).toBeNull();
  });
});
