// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { CheckIn } from "@/types/check-in";
import { PhotoViewer } from "./photo-viewer";

const checkIn: CheckIn = {
  id: "ci-1",
  date: "2026-11-25",
  message: "5 กม. วันนี้ ลมเย็นมาก 🌬️",
  isBackdated: false,
  hasPhoto: true,
  editedAt: null,
  createdAt: "2026-11-25T06:58:00+07:00",
};

afterEach(cleanup);

function open() {
  const onClose = vi.fn();
  render(<PhotoViewer clubId="c" checkIn={checkIn} author="แฟน" onClose={onClose} />);
  return onClose;
}

describe("photo viewer (PRD 6.2: ✕ or Esc closes)", () => {
  it("shows who, when and the message", () => {
    open();
    expect(screen.getByText(/พ\. 25 พ\.ย\. 2569/)).toBeTruthy();
    expect(screen.getByText("“5 กม. วันนี้ ลมเย็นมาก 🌬️”")).toBeTruthy();
  });

  it("closes with the ✕ button", async () => {
    const onClose = open();
    await userEvent.setup().click(screen.getByRole("button", { name: "ปิด" }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("closes with Esc", async () => {
    const onClose = open();
    await userEvent.setup().keyboard("{Escape}");
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("shows a Thai line in place of a photo that cannot be loaded", () => {
    open();
    const img = screen.getByAltText("รูป Check-in เต็มจอ");
    img.dispatchEvent(new Event("error"));
    return screen.findByText("โหลดรูปไม่ได้ ลองปิดแล้วเปิดใหม่อีกครั้ง");
  });
});
