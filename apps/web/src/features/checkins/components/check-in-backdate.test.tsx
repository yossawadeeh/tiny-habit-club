// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, renderHook, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";
import type { CheckIn } from "@/types/check-in";
import * as checkInsApi from "../api/checkins-api";
import type { TodayCheckIn } from "../api/checkins-api";
import { useBackdateTarget } from "../hooks/use-backdate-target";
import { CheckInDialog } from "./check-in-dialog";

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

/** The sheet the club page opens from my calendar's yesterday ([C #63]). */
function renderSheet() {
  const onChanged = vi.fn();
  const onClose = vi.fn();
  renderWithProviders(
    <CheckInDialog clubId="c1" backdate="2026-11-24" onChanged={onChanged} onClose={onClose} />,
  );
  return { onChanged, onClose, user: userEvent.setup() };
}

describe("the backdate sheet (US-6.2, BR-C3)", () => {
  it("backdates from a sheet that sends yesterday's date, with a message", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(day());
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(backdated);
    const { onChanged, onClose, user } = renderSheet();

    const sheet = await screen.findByRole("dialog", { name: "Check-in ย้อนหลัง" });
    expect(await within(sheet).findByText("อ. 24 พ.ย. 2569")).toBeTruthy();
    await user.type(within(sheet).getByRole("textbox"), "ลืมกด");
    await user.click(within(sheet).getByRole("button", { name: "✓ Check-in" }));

    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(onClose).toHaveBeenCalled();
    expect(vi.mocked(checkInsApi.createCheckIn).mock.calls[0]).toEqual([
      "c1",
      { date: "2026-11-24", message: "ลืมกด" },
    ]);
    expect(await screen.findByText("Check-in ย้อนหลังสำเร็จ")).toBeTruthy();
  });

  it("closes the sheet and refreshes when the backdate window has passed", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
      today: "2026-11-26",
      checkIn: null,
      yesterday: { date: "2026-11-25", canBackdate: true, checkIn: null },
    });
    const { onChanged, onClose } = renderSheet();
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(onClose).toHaveBeenCalled();
    expect(checkInsApi.createCheckIn).not.toHaveBeenCalled();
  });

  it("closes the sheet, says why and refreshes when the date moves out of reach while it is open", async () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(day());
    vi.mocked(checkInsApi.createCheckIn).mockRejectedValue(
      makeApiError(400, "CHECKIN_DATE_INVALID", "Check-in ได้เฉพาะวันนี้ หรือย้อนหลังเมื่อวาน"),
    );
    const { onChanged, onClose, user } = renderSheet();

    const sheet = await screen.findByRole("dialog", { name: "Check-in ย้อนหลัง" });
    await user.click(await within(sheet).findByRole("button", { name: "✓ Check-in" }));

    expect(await screen.findByText("Check-in ได้เฉพาะวันนี้ หรือย้อนหลังเมื่อวาน")).toBeTruthy();
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(onClose).toHaveBeenCalled();
  });
});

describe("which day my calendar may backdate (useBackdateTarget, BR-C2, BR-C3)", () => {
  function target(yesterday: Partial<TodayCheckIn["yesterday"]>) {
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue(day(yesterday));
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    );
    return renderHook(() => useBackdateTarget("c1"), { wrapper });
  }

  it("is yesterday while it is not checked in and can be backdated", async () => {
    const { result } = target({});
    await waitFor(() => {
      expect(result.current).toBe("2026-11-24");
    });
  });

  it.each([
    ["is before the club started or I joined", { canBackdate: false }],
    ["was checked in on the day", { checkIn: { ...backdated, isBackdated: false } }],
    ["was backdated already", { checkIn: backdated }],
  ])("is nothing when yesterday %s", async (_name, yesterday) => {
    const { result } = target(yesterday);
    await waitFor(() => {
      expect(checkInsApi.getTodayCheckIn).toHaveBeenCalled();
    });
    expect(result.current).toBeNull();
  });

  it("is nothing before the day has loaded", () => {
    vi.mocked(checkInsApi.getTodayCheckIn).mockReturnValue(new Promise(() => undefined));
    const { result } = target({});
    expect(result.current).toBeNull();
  });
});
