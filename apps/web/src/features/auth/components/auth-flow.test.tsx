// @vitest-environment jsdom
import { cleanup, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes, useLocation } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { ChangePasswordPage } from "@/pages/change-password-page";
import { JoinPage } from "@/pages/join-page";
import { LoginPage } from "@/pages/login-page";
import { makeApiError } from "@/service/api-error";
import { RequireAuth } from "./require-auth";
import * as authApi from "../api/auth-api";

vi.mock("../api/auth-api");

const me = { id: "u1", email: "mind@x.com", displayName: "มายด์", avatarUrl: null };

const apiError = makeApiError;

function Where() {
  const loc = useLocation();
  return <p>at {loc.pathname + loc.search}</p>;
}

function Routes_() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        path="/clubs/:id"
        element={
          <RequireAuth>
            <Where />
          </RequireAuth>
        }
      />
      <Route
        path="/account/password"
        element={
          <RequireAuth>
            <ChangePasswordPage />
          </RequireAuth>
        }
      />
      <Route path="/join/:token" element={<JoinPage />} />
      <Route path="/home" element={<Where />} />
    </Routes>
  );
}

beforeEach(() => {
  vi.mocked(authApi.fetchMe).mockRejectedValue(apiError(401, "UNAUTHENTICATED", "กรุณาเข้าสู่ระบบ"));
});
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("temporary password from the admin (US-12.1 AC4)", () => {
  const temp = { ...me, mustChangePassword: true };

  it("sends the user to set a new password right after logging in, then home", async () => {
    vi.mocked(authApi.login).mockResolvedValue(temp);
    vi.mocked(authApi.changePassword).mockResolvedValue(undefined);
    renderWithProviders(<Routes_ />, { path: "/clubs/abc" });

    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Email"), "mind@x.com");
    await user.type(screen.getByLabelText("Password"), "Temp2345abcd");
    await user.click(screen.getByRole("button", { name: "เข้าสู่ระบบ" }));

    expect(await screen.findByRole("heading", { name: "🔑 ตั้งรหัสผ่านใหม่" })).toBeTruthy();
    expect(screen.queryByText(/^at /)).toBeNull();
    expect(screen.queryByRole("link", { name: "ยกเลิก" })).toBeNull();
    expect(screen.queryByText(/อุปกรณ์อื่นที่ล็อกอินอยู่จะถูกออกจากระบบ/)).toBeNull();
    await user.type(screen.getByLabelText("รหัสผ่านชั่วคราว"), "Temp2345abcd");
    await user.type(screen.getByLabelText("รหัสผ่านใหม่"), "password2");
    await user.type(screen.getByLabelText("พิมพ์รหัสผ่านใหม่อีกครั้ง"), "password2");
    await user.click(screen.getByRole("button", { name: "ตั้งรหัสผ่านใหม่" }));

    expect(await screen.findByText("at /home")).toBeTruthy();
    expect(vi.mocked(authApi.changePassword).mock.calls[0]?.[0]).toEqual({
      currentPassword: "Temp2345abcd",
      newPassword: "password2",
      newPasswordConfirm: "password2",
    });
  });

  it("sends the user to set a new password right after logging in, even when next is the join page", async () => {
    vi.mocked(authApi.login).mockResolvedValue(temp);
    renderWithProviders(<Routes_ />, { path: "/login?next=%2Fjoin%2Fabc%3Fauto%3D1" });

    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Email"), "mind@x.com");
    await user.type(screen.getByLabelText("Password"), "Temp2345abcd");
    await user.click(screen.getByRole("button", { name: "เข้าสู่ระบบ" }));

    expect(await screen.findByRole("heading", { name: "🔑 ตั้งรหัสผ่านใหม่" })).toBeTruthy();
  });

  it("sends a signed-in user from the join page to set a new password first", async () => {
    vi.mocked(authApi.fetchMe).mockResolvedValue(temp);
    renderWithProviders(<Routes_ />, { path: "/join/abc?auto=1" });
    expect(await screen.findByRole("heading", { name: "🔑 ตั้งรหัสผ่านใหม่" })).toBeTruthy();
  });

  it("keeps sending the user back until the password is changed", async () => {
    vi.mocked(authApi.fetchMe).mockResolvedValue(temp);
    renderWithProviders(<Routes_ />, { path: "/clubs/abc" });
    expect(await screen.findByRole("heading", { name: "🔑 ตั้งรหัสผ่านใหม่" })).toBeTruthy();
    expect(screen.queryByText("at /clubs/abc")).toBeNull();
  });
});

describe("auth flow", () => {
  it("sends a guest to login and back to the original page after signing in", async () => {
    vi.mocked(authApi.login).mockResolvedValue(me);
    renderWithProviders(<Routes_ />, { path: "/clubs/abc" });

    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Email"), "mind@x.com");
    await user.type(screen.getByLabelText("Password"), "password1");
    await user.click(screen.getByRole("button", { name: "เข้าสู่ระบบ" }));

    expect(await screen.findByText("at /clubs/abc")).toBeTruthy();
    expect(vi.mocked(authApi.login).mock.calls[0]?.[0]).toEqual({
      email: "mind@x.com",
      password: "password1",
    });
  });

  it("shows the API message for wrong credentials", async () => {
    vi.mocked(authApi.login).mockRejectedValue(
      apiError(401, "INVALID_CREDENTIALS", "Email หรือ Password ไม่ถูกต้อง"),
    );
    renderWithProviders(<Routes_ />, { path: "/login" });

    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Email"), "mind@x.com");
    await user.type(screen.getByLabelText("Password"), "wrong-pass");
    await user.click(screen.getByRole("button", { name: "เข้าสู่ระบบ" }));

    expect((await screen.findByRole("alert")).textContent).toContain("Email หรือ Password ไม่ถูกต้อง");
  });

  it("shows the lockout wait time", async () => {
    vi.mocked(authApi.login).mockRejectedValue(
      apiError(429, "LOGIN_LOCKED", "ลองใหม่ได้ในอีก 15 นาที"),
    );
    renderWithProviders(<Routes_ />, { path: "/login" });

    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Email"), "mind@x.com");
    await user.type(screen.getByLabelText("Password"), "wrong-pass");
    await user.click(screen.getByRole("button", { name: "เข้าสู่ระบบ" }));

    expect((await screen.findByRole("alert")).textContent).toContain("⏳ลองใหม่ได้ในอีก 15 นาที");
  });

  it("does not call the API when the form is invalid", async () => {
    renderWithProviders(<Routes_ />, { path: "/login" });
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "เข้าสู่ระบบ" }));
    await waitFor(() => {
      expect(screen.getByText(/กรุณากรอก Email/)).toBeTruthy();
    });
    expect(authApi.login).not.toHaveBeenCalled();
  });

  it("ignores an external next= target", async () => {
    vi.mocked(authApi.login).mockResolvedValue(me);
    renderWithProviders(<Routes_ />, { path: "/login?next=https://evil.test" });

    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Email"), "mind@x.com");
    await user.type(screen.getByLabelText("Password"), "password1");
    await user.click(screen.getByRole("button", { name: "เข้าสู่ระบบ" }));

    expect(await screen.findByText("at /home")).toBeTruthy();
  });
});
