// @vitest-environment jsdom
import { cleanup, fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import * as checkInsApi from "../api/checkins-api";
import { CheckInControl } from "./check-in-control";

vi.mock("../api/checkins-api", () => {
  return {
    getTodayCheckIn: vi.fn(),
    createCheckIn: vi.fn(),
    editCheckInMessage: vi.fn(),
    cancelCheckIn: vi.fn(),
    uploadCheckInPhoto: vi.fn(),
  };
});

const noYesterday = { date: "2026-11-24", canBackdate: false, checkIn: null };

const withPhoto: CheckIn = {
  id: "ci1",
  date: "2026-11-25",
  message: "5 กม. วันนี้ ลมเย็นมาก 🌬️",
  isBackdated: false,
  hasPhoto: true,
  editedAt: null,
  createdAt: "2026-11-24T23:58:00Z", // 06:58 in Bangkok
};

const photo = new File(["fake image bytes"], "run.jpg", { type: "image/jpeg" });

beforeEach(() => {
  URL.createObjectURL = vi.fn(() => "blob:preview-1");
  URL.revokeObjectURL = vi.fn();
  vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
    today: "2026-11-25",
    checkIn: null,
    yesterday: noYesterday,
  });
});

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

async function openSheet() {
  const onChanged = vi.fn();
  const user = userEvent.setup();
  renderWithProviders(<CheckInControl clubId="c1" checkIn={null} onChanged={onChanged} />);
  await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
  const dialog = await screen.findByRole("dialog", { name: "Check-in วันนี้" });
  await within(dialog).findByText("พ. 25 พ.ย. 2569");
  return { dialog, onChanged, user };
}

describe("adding a photo", () => {
  it("previews and uploads the photo, then checks in with its file id", async () => {
    vi.mocked(checkInsApi.uploadCheckInPhoto).mockResolvedValue({ id: "f1" });
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(withPhoto);
    const { dialog, onChanged, user } = await openSheet();

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), photo);

    expect(within(dialog).getByRole("img", { name: "รูปที่เลือก" }).getAttribute("src")).toBe(
      "blob:preview-1",
    );
    expect(within(dialog).getByText("📍 ระบบลบข้อมูลตำแหน่ง (GPS) ออกจากรูปก่อนแชร์")).toBeTruthy();
    expect(vi.mocked(checkInsApi.uploadCheckInPhoto).mock.calls[0]?.[0]).toBe(photo);
    await user.click(within(dialog).getByRole("button", { name: "✓ Check-in" }));

    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(vi.mocked(checkInsApi.createCheckIn).mock.calls[0]).toEqual([
      "c1",
      { date: "2026-11-25", message: "", fileId: "f1" },
    ]);
  });

  it("removes the photo before sending", async () => {
    vi.mocked(checkInsApi.uploadCheckInPhoto).mockResolvedValue({ id: "f1" });
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue({ ...withPhoto, hasPhoto: false });
    const revoke = vi.spyOn(URL, "revokeObjectURL");
    const { dialog, user } = await openSheet();

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), photo);
    await user.click(within(dialog).getByRole("button", { name: "ลบรูป" }));

    expect(within(dialog).queryByRole("img", { name: "รูปที่เลือก" })).toBeNull();
    expect(revoke).toHaveBeenCalledWith("blob:preview-1");
    await user.click(within(dialog).getByRole("button", { name: "✓ Check-in" }));
    await vi.waitFor(() => {
      expect(checkInsApi.createCheckIn).toHaveBeenCalled();
    });
    expect(vi.mocked(checkInsApi.createCheckIn).mock.calls[0]?.[1]).toEqual({
      date: "2026-11-25",
      message: "",
    });
  });

  it("can't check in while the photo is still uploading", async () => {
    vi.mocked(checkInsApi.uploadCheckInPhoto).mockReturnValue(new Promise(() => undefined));
    const { dialog, user } = await openSheet();

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), photo);

    const submit = within(dialog).getByRole("button", { name: "กำลังอัปโหลดรูป…" });
    expect(submit.hasAttribute("disabled")).toBe(true);
  });

  it("accepts a photo of exactly 10 MB and uploads it", async () => {
    const { dialog, user } = await openSheet();
    vi.mocked(checkInsApi.uploadCheckInPhoto).mockResolvedValue({ id: "f-max" });
    const max = new File([new Uint8Array(10 * 1024 * 1024)], "max.jpg", { type: "image/jpeg" });

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), max);

    expect(checkInsApi.uploadCheckInPhoto).toHaveBeenCalledTimes(1);
  });

  it("rejects a file over 10 MB without uploading it", async () => {
    const { dialog, user } = await openSheet();
    const big = new File([new Uint8Array(10 * 1024 * 1024 + 1)], "big.jpg", { type: "image/jpeg" });

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), big);

    expect(within(dialog).getByRole("alert").textContent).toContain("ไฟล์ต้องมีขนาดไม่เกิน 10 MB");
    expect(checkInsApi.uploadCheckInPhoto).not.toHaveBeenCalled();
  });
});

describe("when the upload fails (AC1.5)", () => {
  it("says nothing was saved and retries the same photo", async () => {
    vi.mocked(checkInsApi.uploadCheckInPhoto)
      .mockRejectedValueOnce(new Error("network down"))
      .mockResolvedValueOnce({ id: "f2" });
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(withPhoto);
    const { dialog, user } = await openSheet();

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), photo);

    const alert = await within(dialog).findByRole("alert");
    expect(alert.textContent).toContain("อัปโหลดรูปไม่สำเร็จ");
    expect(alert.textContent).toContain("ยังไม่ได้ Check-in");
    expect(
      within(dialog).getByRole("button", { name: "✓ Check-in" }).hasAttribute("disabled"),
    ).toBe(true);

    await user.click(within(alert).getByRole("button", { name: "ลองใหม่" }));
    await vi.waitFor(() => {
      expect(within(dialog).queryByRole("alert")).toBeNull();
    });
    expect(vi.mocked(checkInsApi.uploadCheckInPhoto).mock.calls[1]?.[0]).toBe(photo);
    await user.click(within(dialog).getByRole("button", { name: "✓ Check-in" }));
    await vi.waitFor(() => {
      expect(vi.mocked(checkInsApi.createCheckIn).mock.calls[0]?.[1]).toEqual({
        date: "2026-11-25",
        message: "",
        fileId: "f2",
      });
    });
  });

  it("can check in without the photo instead", async () => {
    vi.mocked(checkInsApi.uploadCheckInPhoto).mockRejectedValue(
      makeApiError(429, "PHOTO_RATE_LIMIT", "อัปโหลดรูปได้ไม่เกิน 30 ครั้งต่อวัน ลองใหม่พรุ่งนี้"),
    );
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue({ ...withPhoto, hasPhoto: false });
    const { dialog, user } = await openSheet();

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), photo);
    const alert = await within(dialog).findByRole("alert");
    expect(alert.textContent).toContain("อัปโหลดรูปได้ไม่เกิน 30 ครั้งต่อวัน");
    // Any other photo would be refused too until tomorrow.
    expect(within(alert).queryByRole("button", { name: "ลองใหม่" })).toBeNull();
    expect(within(alert).queryByRole("button", { name: "เลือกรูปอื่น" })).toBeNull();

    await user.click(within(alert).getByRole("button", { name: "ไม่ใส่รูป" }));
    await user.click(within(dialog).getByRole("button", { name: "✓ Check-in" }));
    await vi.waitFor(() => {
      expect(vi.mocked(checkInsApi.createCheckIn).mock.calls[0]?.[1]).toEqual({
        date: "2026-11-25",
        message: "",
      });
    });
  });
});

describe("an unsupported file", () => {
  it("offers to pick another photo instead of retrying the same one", async () => {
    vi.mocked(checkInsApi.uploadCheckInPhoto).mockRejectedValue(
      makeApiError(400, "PHOTO_TYPE", "รับเฉพาะไฟล์ JPG, PNG และ WebP"),
    );
    const { dialog, user } = await openSheet();

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), photo);

    const alert = await within(dialog).findByRole("alert");
    expect(alert.textContent).toContain("รับเฉพาะไฟล์ JPG, PNG และ WebP");
    expect(within(alert).getByRole("button", { name: "เลือกรูปอื่น" })).toBeTruthy();
    expect(within(alert).queryByRole("button", { name: "ลองใหม่" })).toBeNull();
  });
});

describe("abandoning an upload", () => {
  it("cancels the request when the photo is removed mid-upload", async () => {
    vi.mocked(checkInsApi.uploadCheckInPhoto).mockReturnValue(new Promise(() => undefined));
    const { dialog, user } = await openSheet();

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), photo);
    const signal = vi.mocked(checkInsApi.uploadCheckInPhoto).mock.calls[0]?.[1];
    expect(signal?.aborted).toBe(false);
    await user.click(within(dialog).getByRole("button", { name: "ลบรูป" }));

    expect(signal?.aborted).toBe(true);
  });

  it("cancels the request when the sheet is closed mid-upload", async () => {
    vi.mocked(checkInsApi.uploadCheckInPhoto).mockReturnValue(new Promise(() => undefined));
    const { dialog, user } = await openSheet();

    await user.upload(within(dialog).getByLabelText("เพิ่มรูป"), photo);
    await user.click(within(dialog).getByRole("button", { name: "ปิด" }));

    expect(vi.mocked(checkInsApi.uploadCheckInPhoto).mock.calls[0]?.[1]?.aborted).toBe(true);
  });
});

describe("seeing the photo", () => {
  it("says so when the photo can't be loaded", async () => {
    const user = userEvent.setup();
    renderWithProviders(<CheckInControl clubId="c1" checkIn={withPhoto} onChanged={vi.fn()} />);

    fireEvent.error(screen.getByRole("img", { name: "รูป Check-in" }));
    expect(screen.getByRole("img", { name: "รูป Check-in (โหลดรูปไม่ได้)" }).textContent).toContain(
      "🖼️",
    );

    await user.click(screen.getByRole("button", { name: "ดูรูป Check-in" }));
    const viewer = await screen.findByRole("dialog", { name: "ดูรูป Check-in" });
    fireEvent.error(within(viewer).getByRole("img", { name: "รูป Check-in เต็มจอ" }));
    expect(within(viewer).getByText("โหลดรูปไม่ได้ ลองปิดแล้วเปิดใหม่อีกครั้ง")).toBeTruthy();
  });

  it("shows a thumbnail that opens the full photo", async () => {
    const user = userEvent.setup();
    renderWithProviders(<CheckInControl clubId="c1" checkIn={withPhoto} onChanged={vi.fn()} />);

    const thumb = screen.getByRole("img", { name: "รูป Check-in" });
    expect(thumb.getAttribute("src")).toMatch(/\/clubs\/c1\/check-ins\/ci1\/photo$/);
    await user.click(screen.getByRole("button", { name: "ดูรูป Check-in" }));

    const viewer = await screen.findByRole("dialog", { name: "ดูรูป Check-in" });
    expect(within(viewer).getByRole("img", { name: "รูป Check-in เต็มจอ" })).toBeTruthy();
    expect(within(viewer).getByText("พ. 25 พ.ย. 2569 06:58 น.")).toBeTruthy();
    expect(within(viewer).getByText("“5 กม. วันนี้ ลมเย็นมาก 🌬️”")).toBeTruthy();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();

    await user.click(screen.getByRole("button", { name: "ดูรูป Check-in" }));
    const again = await screen.findByRole("dialog", { name: "ดูรูป Check-in" });
    const backdrop = again.parentElement;
    if (!backdrop) throw new Error("dialog has no backdrop");
    await user.click(backdrop);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("shows no thumbnail when there is no photo", () => {
    renderWithProviders(
      <CheckInControl
        clubId="c1"
        checkIn={{ ...withPhoto, hasPhoto: false }}
        onChanged={vi.fn()}
      />,
    );
    expect(screen.queryByRole("img", { name: "รูป Check-in" })).toBeNull();
  });
});

describe("on the club page ([C #52])", () => {
  it("shows only a ✅ ทำแล้ว chip that opens today's popup", async () => {
    const onOpen = vi.fn();
    renderWithProviders(
      <CheckInControl clubId="c1" checkIn={withPhoto} onChanged={vi.fn()} onOpen={onOpen} />,
    );
    expect(screen.queryByRole("img")).toBeNull();
    expect(screen.queryByRole("button", { name: "✏️ แก้ข้อความ" })).toBeNull();
    expect(screen.queryByRole("button", { name: "ยกเลิก" })).toBeNull();
    await userEvent.setup().click(screen.getByRole("button", { name: /✅ ทำแล้ว เมื่อ/u }));
    expect(onOpen).toHaveBeenCalledOnce();
  });
});
