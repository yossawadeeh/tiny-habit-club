// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import * as checkInsApi from "../api/checkins-api";
import type { TodayCheckIn } from "../api/checkins-api";
import { BackdateBar } from "./backdate-bar";

vi.mock("../api/checkins-api");

const backdated: CheckIn = {
  id: "ci-y",
  date: "2026-11-24",
  message: null,
  isBackdated: true,
  hasPhoto: false,
  editedAt: null,
  createdAt: "2026-11-25T02:00:00Z",
};

function day(yesterday: Partial<TodayCheckIn["yesterday"]> = {}): TodayCheckIn {
  return {
    today: "2026-11-25",
    checkIn: null,
    yesterday: { date: "2026-11-24", canBackdate: true, checkIn: null, ...yesterday },
  };
}

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

function renderBar(onChanged = vi.fn()) {
  renderWithProviders(<BackdateBar clubId="c1" onChanged={onChanged} />);
  return { onChanged, user: userEvent.setup() };
}

describe("yesterday not checked in yet", () => {
  it("offers to backdate yesterday until midnight", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(day());
    renderBar();
    expect(
      await screen.findByText("เมื่อวาน (อ. 24 พ.ย. 2569) ยังไม่ได้ Check-in · ย้อนหลังได้ถึงเที่ยงคืนนี้"),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Check-in ย้อนหลัง" })).toBeTruthy();
  });

  it("backdates from a sheet that sends yesterday's date", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(day());
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(backdated);
    const { onChanged, user } = renderBar();

    await user.click(await screen.findByRole("button", { name: "Check-in ย้อนหลัง" }));
    const sheet = await screen.findByRole("dialog", { name: "Check-in ย้อนหลัง" });
    expect(await within(sheet).findByText("อ. 24 พ.ย. 2569")).toBeTruthy();
    await user.type(within(sheet).getByRole("textbox"), "ลืมกด");
    await user.click(within(sheet).getByRole("button", { name: "✓ Check-in" }));

    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(vi.mocked(checkInsApi.createCheckIn).mock.calls[0]).toEqual([
      "c1",
      { date: "2026-11-24", message: "ลืมกด" },
    ]);
    expect(await screen.findByText("Check-in ย้อนหลังสำเร็จ")).toBeTruthy();
  });

  it("closes the sheet and refreshes when the backdate window has passed", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn)
      .mockResolvedValueOnce(day())
      .mockResolvedValue({
        today: "2026-11-26",
        checkIn: null,
        yesterday: { date: "2026-11-25", canBackdate: true, checkIn: null },
      });
    const { onChanged, user } = renderBar();

    await user.click(await screen.findByRole("button", { name: "Check-in ย้อนหลัง" }));
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(checkInsApi.createCheckIn).not.toHaveBeenCalled();
  });
});

describe("the day moves on while the sheet is open", () => {
  it("closes the sheet, says why and refreshes when the date is out of reach", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(day());
    vi.mocked(checkInsApi.createCheckIn).mockRejectedValue(
      makeApiError(400, "CHECKIN_DATE_INVALID", "Check-in ได้เฉพาะวันนี้ หรือย้อนหลังเมื่อวาน"),
    );
    const { onChanged, user } = renderBar();

    await user.click(await screen.findByRole("button", { name: "Check-in ย้อนหลัง" }));
    const sheet = await screen.findByRole("dialog", { name: "Check-in ย้อนหลัง" });
    await user.click(within(sheet).getByRole("button", { name: "✓ Check-in" }));

    expect(await screen.findByText("Check-in ได้เฉพาะวันนี้ หรือย้อนหลังเมื่อวาน")).toBeTruthy();
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("no bar", () => {
  it("hides when yesterday is before the club started or I joined", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(day({ canBackdate: false }));
    renderBar();
    await vi.waitFor(() => {
      expect(checkInsApi.getTodayCheckIn).toHaveBeenCalled();
    });
    expect(screen.queryByRole("button", { name: "Check-in ย้อนหลัง" })).toBeNull();
    expect(screen.queryByText(/เมื่อวาน/)).toBeNull();
  });

  it("hides when yesterday was checked in on the day ([C #42]: cancel it from the history)", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(
      day({ checkIn: { ...backdated, isBackdated: false } }),
    );
    renderBar();
    await vi.waitFor(() => {
      expect(checkInsApi.getTodayCheckIn).toHaveBeenCalled();
    });
    expect(screen.queryByText(/เมื่อวาน/)).toBeNull();
  });
});

describe("yesterday backdated", () => {
  it("says so and cancels after confirming ([C #32])", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(day({ checkIn: backdated }));
    vi.mocked(checkInsApi.cancelCheckIn).mockResolvedValue();
    const { onChanged, user } = renderBar();

    expect(await screen.findByText("↩️ เมื่อวาน (อ. 24 พ.ย. 2569) Check-in ย้อนหลังแล้ว")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "ยกเลิก" }));
    const confirm = await screen.findByRole("dialog", { name: "ยกเลิก Check-in ของเมื่อวานไหม?" });
    expect(checkInsApi.cancelCheckIn).not.toHaveBeenCalled();
    await user.click(within(confirm).getByRole("button", { name: "ยกเลิก Check-in" }));

    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(checkInsApi.cancelCheckIn).toHaveBeenCalledWith("c1", "ci-y");
  });
});
