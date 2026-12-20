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

describe("sidebar stays in view while the page scrolls (task 067)", () => {
  async function sidebar() {
    renderWithProviders(<AppRoutes />, { path: "/home" });
    const nav = await screen.findByRole("navigation", { name: "เมนูหลัก" });
    return nav;
  }

  it("sticks to the window from md up, at the height of the window", async () => {
    const nav = await sidebar();
    const classes = nav.className.split(/\s+/);
    expect(classes).toContain("md:sticky");
    expect(classes.some((c) => c.startsWith("md:top-"))).toBe(true);
    // as tall as the window leaves room for: never cut off by it, never taller than the frame
    // on a short page (page padding + frame padding = 50px on each side)
    expect(classes).toContain("md:top-[50px]");
    expect(classes.some((c) => /^md:h-\[calc\(100dvh-\d+px\)\]$/.test(c))).toBe(true);
    // its column is the (stretched) parent, so the sticky box has the whole page to travel in
    expect(nav.parentElement?.className).toContain("md:block");
  });

  it("does not clip the account menu: the nav itself has no overflow", async () => {
    const nav = await sidebar();
    expect(nav.className).not.toMatch(/overflow/);
  });

  it("scrolls only the club list, so the create and account buttons never leave the sidebar", async () => {
    const nav = await sidebar();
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
