// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import { AccountMenu } from "./account-menu";
import { ChangePasswordForm } from "./change-password-form";
import * as authApi from "../api/auth-api";

vi.mock("../api/auth-api");

const me = { id: "u1", email: "mind@x.com", displayName: "มายด์", avatarUrl: null };

beforeEach(() => {
  vi.mocked(authApi.fetchMe).mockResolvedValue(me);
});
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

function MenuRoutes() {
  return (
    <Routes>
      <Route path="/home" element={<AccountMenu />} />
      <Route path="/" element={<p>landing page</p>} />
    </Routes>
  );
}

describe("account menu", () => {
  it("shows the user and opens the account actions, with join-a-club before logout", async () => {
    renderWithProviders(<MenuRoutes />, { path: "/home" });
    const button = await screen.findByRole("button", { name: "เมนูบัญชี" });
    expect(button.textContent).toContain("mind@x.com");

    await userEvent.setup().click(button);
    const menu = screen.getByRole("menu");
    const items = within(menu)
      .getAllByRole("menuitem")
      .map((el) => el.textContent);
    expect(items).toEqual(["👤 โปรไฟล์ของฉัน", "🔑 เปลี่ยนรหัสผ่าน", "🔗 เข้าร่วม Club", "🚪 ออกจากระบบ"]);
    expect(
      within(menu).getByRole("menuitem", { name: "🔗 เข้าร่วม Club" }).getAttribute("href"),
    ).toBe("/account/join");
  });

  it("asks for confirmation, then logs out, clears the tab's unsent chat and goes to the landing page", async () => {
    vi.mocked(authApi.logout).mockResolvedValue();
    sessionStorage.setItem(
      "thc.chat.unsent.u1.c1",
      '[{"clientMsgId":"x","body":"ลับ","createdAt":"t"}]',
    );
    renderWithProviders(<MenuRoutes />, { path: "/home" });
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "เมนูบัญชี" }));
    await user.click(screen.getByRole("menuitem", { name: "🚪 ออกจากระบบ" }));

    const dialog = screen.getByRole("dialog", { name: "ออกจากระบบไหม?" });
    expect(authApi.logout).not.toHaveBeenCalled();
    await user.click(within(dialog).getByRole("button", { name: "ออกจากระบบ" }));

    expect(await screen.findByText("landing page")).toBeTruthy();
    expect(authApi.logout).toHaveBeenCalledTimes(1);
    expect(sessionStorage.getItem("thc.chat.unsent.u1.c1")).toBeNull();
  });

  it("closes the confirmation without logging out on cancel", async () => {
    renderWithProviders(<MenuRoutes />, { path: "/home" });
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "เมนูบัญชี" }));
    await user.click(screen.getByRole("menuitem", { name: "🚪 ออกจากระบบ" }));
    await user.click(screen.getByRole("button", { name: "ยกเลิก" }));

    expect(screen.queryByRole("dialog")).toBeNull();
    expect(authApi.logout).not.toHaveBeenCalled();
  });
});

describe("change password", () => {
  async function fill(current: string, next: string, confirm: string) {
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("รหัสผ่านปัจจุบัน"), current);
    await user.type(screen.getByLabelText("รหัสผ่านใหม่"), next);
    await user.type(screen.getByLabelText("พิมพ์รหัสผ่านใหม่อีกครั้ง"), confirm);
    await user.click(screen.getByRole("button", { name: "เปลี่ยนรหัสผ่าน" }));
  }

  it("fills the width of the page instead of stopping at a narrow box", () => {
    const { container } = renderWithProviders(<ChangePasswordForm />);
    expect(container.querySelector("form")?.className).not.toMatch(/max-w-/);
  });

  it("shows a toast and clears the form after a successful change", async () => {
    vi.mocked(authApi.changePassword).mockResolvedValue();
    renderWithProviders(<ChangePasswordForm />);
    await fill("password1", "new-password", "new-password");

    expect((await screen.findByRole("status")).textContent).toBe("เปลี่ยนรหัสผ่านแล้ว");
    expect(screen.getByLabelText<HTMLInputElement>("รหัสผ่านปัจจุบัน").value).toBe("");
  });

  it("shows the wrong-current-password message under that field", async () => {
    vi.mocked(authApi.changePassword).mockRejectedValue(
      makeApiError(400, "CURRENT_PASSWORD_WRONG", "รหัสผ่านปัจจุบันไม่ถูกต้อง"),
    );
    renderWithProviders(<ChangePasswordForm />);
    await fill("wrong-pass", "new-password", "new-password");

    expect(await screen.findByText(/รหัสผ่านปัจจุบันไม่ถูกต้อง/)).toBeTruthy();
  });

  it("checks the new password locally before calling the API", async () => {
    renderWithProviders(<ChangePasswordForm />);
    await fill("password1", "short", "short");

    expect(await screen.findByText(/Password ต้องยาว 8–72 ตัวอักษร/)).toBeTruthy();
    expect(authApi.changePassword).not.toHaveBeenCalled();
  });
});
