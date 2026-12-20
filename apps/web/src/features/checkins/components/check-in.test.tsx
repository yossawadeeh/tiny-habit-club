// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import * as checkInsApi from "../api/checkins-api";
import { CheckInControl } from "./check-in-control";

vi.mock("../api/checkins-api");

const noYesterday = { date: "2026-11-24", canBackdate: false, checkIn: null };

const done: CheckIn = {
  id: "ci1",
  date: "2026-11-25",
  message: "5 กม. เหนื่อยมาก 😂",
  isBackdated: false,
  hasPhoto: false,
  editedAt: null,
  createdAt: "2026-11-24T23:58:00Z", // 06:58 in Bangkok
};

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

function renderControl(checkIn: CheckIn | null, onChanged = vi.fn()) {
  renderWithProviders(<CheckInControl clubId="c1" checkIn={checkIn} onChanged={onChanged} />);
  return { onChanged, user: userEvent.setup() };
}

describe("checking in", () => {
  it("opens the sheet with the server's date and saves without a message", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
      today: "2026-11-25",
      checkIn: null,
      yesterday: noYesterday,
    });
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue({ ...done, message: null });
    const { onChanged, user } = renderControl(null);

    await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
    const dialog = await screen.findByRole("dialog", { name: "Check-in วันนี้" });
    expect(await within(dialog).findByText("พ. 25 พ.ย. 2569")).toBeTruthy();
    await user.click(within(dialog).getByRole("button", { name: "✓ Check-in" }));

    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(vi.mocked(checkInsApi.createCheckIn).mock.calls[0]).toEqual([
      "c1",
      { date: "2026-11-25", message: "" },
    ]);
    expect(await screen.findByText("Check-in สำเร็จ")).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("says it was saved as backdated when it lands after midnight ([C #43])", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
      today: "2026-11-25",
      checkIn: null,
      yesterday: noYesterday,
    });
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue({ ...done, isBackdated: true });
    const { user } = renderControl(null);

    await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
    const dialog = await screen.findByRole("dialog", { name: "Check-in วันนี้" });
    await within(dialog).findByText("พ. 25 พ.ย. 2569");
    await user.click(within(dialog).getByRole("button", { name: "✓ Check-in" }));
    expect(await screen.findByText("Check-in ย้อนหลังสำเร็จ")).toBeTruthy();
  });

  it("asks the server for today every time the sheet opens", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn)
      .mockResolvedValueOnce({ today: "2026-11-25", checkIn: null, yesterday: noYesterday })
      .mockResolvedValueOnce({ today: "2026-11-26", checkIn: null, yesterday: noYesterday });
    const { user } = renderControl(null);

    await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
    expect(await screen.findByText("พ. 25 พ.ย. 2569")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "ปิด" }));
    await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
    expect(await screen.findByText("พฤ. 26 พ.ย. 2569")).toBeTruthy();
  });

  it("closes the sheet when another tab already checked in today", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
      today: "2026-11-25",
      checkIn: done,
      yesterday: noYesterday,
    });
    const { onChanged, user } = renderControl(null);

    await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(checkInsApi.createCheckIn).not.toHaveBeenCalled();
  });

  it("counts characters and blocks a message over 500", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
      today: "2026-11-25",
      checkIn: null,
      yesterday: noYesterday,
    });
    const { user } = renderControl(null);

    await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
    const field = await screen.findByLabelText(/ข้อความ/);
    await user.click(field);
    await user.paste("🔥".repeat(501));
    expect(screen.getByText("501/500")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "✓ Check-in" }));
    expect(await screen.findByText(/ข้อความต้องยาวไม่เกิน 500 ตัวอักษร/)).toBeTruthy();
    expect(checkInsApi.createCheckIn).not.toHaveBeenCalled();
  });

  it("keeps the sheet open and shows the error when saving fails", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
      today: "2026-11-25",
      checkIn: null,
      yesterday: noYesterday,
    });
    vi.mocked(checkInsApi.createCheckIn).mockRejectedValue(
      makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง"),
    );
    const { onChanged, user } = renderControl(null);

    await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
    await user.click(await screen.findByRole("button", { name: "✓ Check-in" }));
    expect((await screen.findByRole("alert")).textContent).toContain("เกิดข้อผิดพลาด");
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(onChanged).not.toHaveBeenCalled();
  });

  it("can't send twice while saving (double click)", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
      today: "2026-11-25",
      checkIn: null,
      yesterday: noYesterday,
    });
    vi.mocked(checkInsApi.createCheckIn).mockReturnValue(new Promise(() => undefined));
    const { user } = renderControl(null);

    await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
    const save = await screen.findByRole("button", { name: "✓ Check-in" });
    await user.dblClick(save);
    expect(checkInsApi.createCheckIn).toHaveBeenCalledTimes(1);
  });
});

describe("after checking in", () => {
  it("shows when it was done in Bangkok time, the message and the actions", () => {
    renderControl(done);
    expect(screen.getByText("✅ ทำแล้ว เมื่อ 06:58 น.")).toBeTruthy();
    expect(screen.getByText(/5 กม\. เหนื่อยมาก/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "✏️ แก้ข้อความ" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "ยกเลิก" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "✓ Check-in วันนี้" })).toBeNull();
  });

  it("labels an edited message", () => {
    renderControl({ ...done, editedAt: "2026-11-25T00:05:00Z" });
    expect(screen.getByText(/แก้ไขแล้ว/)).toBeTruthy();
  });

  it("edits the message", async () => {
    vi.mocked(checkInsApi.editCheckInMessage).mockResolvedValue({ ...done, message: "ลมเย็นมาก" });
    const { onChanged, user } = renderControl(done);

    await user.click(screen.getByRole("button", { name: "✏️ แก้ข้อความ" }));
    const dialog = screen.getByRole("dialog", { name: "แก้ข้อความ" });
    const field = within(dialog).getByLabelText(/ข้อความ/);
    await user.clear(field);
    await user.type(field, "ลมเย็นมาก");
    await user.click(within(dialog).getByRole("button", { name: "บันทึก" }));

    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(vi.mocked(checkInsApi.editCheckInMessage).mock.calls[0]).toEqual([
      "c1",
      "ci1",
      "ลมเย็นมาก",
    ]);
  });

  it("asks before cancelling and says what will be deleted", async () => {
    vi.mocked(checkInsApi.cancelCheckIn).mockResolvedValue();
    const { onChanged, user } = renderControl(done);

    await user.click(screen.getByRole("button", { name: "ยกเลิก" }));
    const dialog = screen.getByRole("dialog", { name: "ยกเลิก Check-in วันนี้ไหม?" });
    expect(dialog.textContent).toContain("รูป ข้อความ และ Reaction");
    await user.click(within(dialog).getByRole("button", { name: "ไม่ยกเลิก" }));
    expect(checkInsApi.cancelCheckIn).not.toHaveBeenCalled();
    expect(screen.queryByRole("dialog")).toBeNull();

    await user.click(screen.getByRole("button", { name: "ยกเลิก" }));
    await user.click(screen.getByRole("button", { name: "ยกเลิก Check-in" }));
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(vi.mocked(checkInsApi.cancelCheckIn).mock.calls[0]).toEqual(["c1", "ci1"]);
  });

  it("refreshes the page when the check-in is already gone (another tab)", async () => {
    vi.mocked(checkInsApi.editCheckInMessage).mockRejectedValue(
      makeApiError(404, "CHECKIN_NOT_FOUND", "ไม่พบ Check-in นี้"),
    );
    vi.mocked(checkInsApi.cancelCheckIn).mockRejectedValue(
      makeApiError(409, "CHECKIN_CANCEL_CLOSED", "ยกเลิกได้เฉพาะ Check-in ของวันนี้"),
    );
    const { onChanged, user } = renderControl(done);

    await user.click(screen.getByRole("button", { name: "✏️ แก้ข้อความ" }));
    await user.click(screen.getByRole("button", { name: "บันทึก" }));
    expect((await screen.findByRole("alert")).textContent).toContain("ไม่พบ Check-in นี้");
    expect(onChanged).toHaveBeenCalledTimes(1);
    await user.keyboard("{Escape}");

    await user.click(screen.getByRole("button", { name: "ยกเลิก" }));
    await user.click(screen.getByRole("button", { name: "ยกเลิก Check-in" }));
    expect((await screen.findByRole("alert")).textContent).toContain("ยกเลิกได้เฉพาะ");
    expect(onChanged).toHaveBeenCalledTimes(2);
  });

  it("closes dialogs with Escape", async () => {
    const { user } = renderControl(done);
    await user.click(screen.getByRole("button", { name: "ยกเลิก" }));
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("a sheet requested from outside, e.g. my calendar's today ([C #66])", () => {
  const today = { today: "2026-11-25", checkIn: null, yesterday: noYesterday };

  it("opens the same sheet when the request number goes up, and not before", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(today);
    const view = renderWithProviders(
      <CheckInControl clubId="c1" checkIn={null} onChanged={vi.fn()} openRequest={0} />,
    );
    expect(screen.queryByRole("dialog")).toBeNull();

    view.rerender(
      <CheckInControl clubId="c1" checkIn={null} onChanged={vi.fn()} openRequest={1} />,
    );
    const dialog = await screen.findByRole("dialog", { name: "Check-in วันนี้" });
    expect(await within(dialog).findByText("พ. 25 พ.ย. 2569")).toBeTruthy();
  });

  it("does not reopen after the sheet is closed, and ignores a request once I have checked in", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(today);
    const view = renderWithProviders(
      <CheckInControl clubId="c1" checkIn={null} onChanged={vi.fn()} openRequest={1} />,
    );
    // Mounted with a request already counted (a remount): nothing opens.
    expect(screen.queryByRole("dialog")).toBeNull();

    view.rerender(
      <CheckInControl clubId="c1" checkIn={null} onChanged={vi.fn()} openRequest={2} />,
    );
    await screen.findByRole("dialog", { name: "Check-in วันนี้" });
    await userEvent.setup().click(screen.getByRole("button", { name: "ปิด" }));
    expect(screen.queryByRole("dialog")).toBeNull();

    view.rerender(
      <CheckInControl clubId="c1" checkIn={done} onChanged={vi.fn()} openRequest={3} />,
    );
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});
