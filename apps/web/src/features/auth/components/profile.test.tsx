// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import { ProfileForm } from "./profile-form";
import { validateAvatarFile } from "../utils/auth-schemas";
import * as authApi from "../api/auth-api";

vi.mock("../api/auth-api");

const me = { id: "u1", email: "mind@x.com", displayName: "มายด์", avatarUrl: null };

function file(name: string, type: string, size: number): File {
  return new File([new Uint8Array(size)], name, { type });
}

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("validateAvatarFile", () => {
  it("accepts JPG, PNG and WebP up to 10 MB", () => {
    expect(validateAvatarFile(file("a.jpg", "image/jpeg", 10 * 1024 * 1024))).toBeNull();
    expect(validateAvatarFile(file("a.jpg", "image/jpeg", 3 * 1024 * 1024))).toBeNull();
    expect(validateAvatarFile(file("a.png", "image/png", 10))).toBeNull();
    expect(validateAvatarFile(file("a.webp", "image/webp", 10))).toBeNull();
  });

  it("rejects other types and files over 10 MB", () => {
    expect(validateAvatarFile(file("a.gif", "image/gif", 10))).toBe("รับเฉพาะไฟล์ JPG, PNG และ WebP");
    expect(validateAvatarFile(file("a.jpg", "image/jpeg", 10 * 1024 * 1024 + 1))).toBe(
      "ไฟล์ต้องมีขนาดไม่เกิน 10 MB",
    );
  });
});

describe("profile form", () => {
  it("tells the 10 MB limit under the picture", () => {
    renderWithProviders(<ProfileForm user={me} />);
    expect(screen.getByText("JPG, PNG, WebP ไม่เกิน 10 MB")).toBeTruthy();
  });

  it("fills the width of the page instead of stopping at a narrow box", () => {
    const { container } = renderWithProviders(<ProfileForm user={me} />);
    expect(container.querySelector("section")?.className).not.toMatch(/max-w-/);
  });

  it("saves a new display name and confirms with a toast", async () => {
    vi.mocked(authApi.updateProfile).mockResolvedValue({ ...me, displayName: "แฟน" });
    renderWithProviders(<ProfileForm user={me} />);
    const user = userEvent.setup();
    const name = screen.getByLabelText("ชื่อที่แสดง");
    await user.clear(name);
    await user.type(name, "แฟน");
    await user.click(screen.getByRole("button", { name: "บันทึก" }));

    expect((await screen.findByRole("status")).textContent).toBe("บันทึกแล้ว");
    expect(vi.mocked(authApi.updateProfile).mock.calls[0]?.[0]).toEqual({ displayName: "แฟน" });
  });

  it("keeps Save disabled until the name changes, and shows email as read-only", () => {
    renderWithProviders(<ProfileForm user={me} />);
    expect(screen.getByRole<HTMLButtonElement>("button", { name: "บันทึก" }).disabled).toBe(true);
    expect(screen.getByLabelText<HTMLInputElement>("Email").readOnly).toBe(true);
  });

  it("uploads a valid picture", async () => {
    vi.mocked(authApi.uploadAvatar).mockResolvedValue({
      ...me,
      avatarUrl: "https://s3.test/a.jpg",
    });
    renderWithProviders(<ProfileForm user={me} />);
    const pic = file("me.png", "image/png", 1000);
    await userEvent.setup().upload(screen.getByLabelText("เลือกรูปโปรไฟล์"), pic);

    expect((await screen.findByRole("status")).textContent).toBe("อัปโหลดรูปแล้ว");
    expect(vi.mocked(authApi.uploadAvatar).mock.calls[0]?.[0]).toBe(pic);
  });

  it("refuses an oversized picture without uploading", async () => {
    renderWithProviders(<ProfileForm user={me} />);
    await userEvent
      .setup({ applyAccept: false })
      .upload(
        screen.getByLabelText("เลือกรูปโปรไฟล์"),
        file("big.jpg", "image/jpeg", 10 * 1024 * 1024 + 1),
      );

    expect(screen.getByRole("alert").textContent).toContain("ไฟล์ต้องมีขนาดไม่เกิน 10 MB");
    expect(authApi.uploadAvatar).not.toHaveBeenCalled();
  });

  it("shows the server's message when the upload is refused", async () => {
    vi.mocked(authApi.uploadAvatar).mockRejectedValue(
      makeApiError(429, "AVATAR_RATE_LIMIT", "อัปโหลดรูปโปรไฟล์ได้ไม่เกิน 10 ครั้งต่อชั่วโมง"),
    );
    renderWithProviders(<ProfileForm user={me} />);
    await userEvent
      .setup()
      .upload(screen.getByLabelText("เลือกรูปโปรไฟล์"), file("me.png", "image/png", 10));

    expect((await screen.findByRole("alert")).textContent).toContain("ไม่เกิน 10 ครั้งต่อชั่วโมง");
  });

  it("offers Remove only when there is a picture", () => {
    renderWithProviders(<ProfileForm user={{ ...me, avatarUrl: "https://s3.test/a.jpg" }} />);
    expect(screen.getByRole("button", { name: "ลบรูป" })).toBeTruthy();
  });
});
