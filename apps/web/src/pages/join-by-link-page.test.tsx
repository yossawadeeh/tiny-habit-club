// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AppRoutes } from "@/app";
import { renderWithProviders } from "@/test-utils";

const { getMock } = vi.hoisted(() => ({ getMock: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get: getMock, post: vi.fn() } }));

const me = { id: "u1", email: "mind@x.com", displayName: "มายด์", avatarUrl: null };
const TOKEN = "Xk3p9QwLm2Zt7RvB5nYhJa";

beforeEach(() => {
  getMock.mockImplementation((url: string) => {
    if (url === "/clubs")
      return Promise.resolve({ data: { apiVersion: "1.0.0", data: { items: [] } } });
    if (url === "/auth/me")
      return Promise.resolve({ data: { apiVersion: "1.0.0", data: { item: me } } });
    // The invite preview: never answers, so the join page stays on its skeleton.
    return new Promise(() => undefined);
  });
});
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("join by link page (/account/join)", () => {
  it("is one of the actions on the mobile /account page, and opens the page", async () => {
    const user = userEvent.setup();
    renderWithProviders(<AppRoutes />, { path: "/account" });
    await user.click(await screen.findByRole("menuitem", { name: "🔗 เข้าร่วม Club" }));
    expect(await screen.findByRole("heading", { name: "🔗 เข้าร่วม Club" })).toBeTruthy();
  });

  it("is a signed-in page with a title and the link form", async () => {
    renderWithProviders(<AppRoutes />, { path: "/account/join" });
    expect(await screen.findByRole("heading", { name: "🔗 เข้าร่วม Club" })).toBeTruthy();
    expect(screen.getByRole("navigation", { name: "เมนูหลัก" })).toBeTruthy();
    expect(screen.getByLabelText("ลิงก์เชิญ")).toBeTruthy();
  });

  it("an invalid link shows the error and does not leave the page", async () => {
    const user = userEvent.setup();
    renderWithProviders(<AppRoutes />, { path: "/account/join" });
    await user.type(await screen.findByLabelText("ลิงก์เชิญ"), "https://evil.example/{Enter}");
    expect((await screen.findByRole("alert")).textContent).toContain(
      "ลิงก์ไม่ถูกต้อง ลองคัดลอกลิงก์จากเพื่อนอีกครั้ง",
    );
    expect(screen.getByRole("heading", { name: "🔗 เข้าร่วม Club" })).toBeTruthy();
  });

  it("a valid link opens the join page of the token (it asks the server for that invite)", async () => {
    const user = userEvent.setup();
    renderWithProviders(<AppRoutes />, { path: "/account/join" });
    await user.type(
      await screen.findByLabelText("ลิงก์เชิญ"),
      `https://tinyhabit.club/join/${TOKEN}/{Enter}`,
    );
    expect(await screen.findByLabelText("กำลังโหลด")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "🔗 เข้าร่วม Club" })).toBeNull();
    const urls = getMock.mock.calls.map(([url]) => url as string);
    expect(urls.some((u) => u.includes(TOKEN))).toBe(true);
  });
});
