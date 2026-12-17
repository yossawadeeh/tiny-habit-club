// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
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
    expect(bottom.querySelectorAll("a")).toHaveLength(3);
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
