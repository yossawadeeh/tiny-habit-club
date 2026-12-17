// @vitest-environment jsdom
import { act, cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { makeApiError } from "@/service/api-error";
import { mockReducedMotion, renderWithProviders } from "@/test-utils";
import type { CheckIn } from "@/types/check-in";
import * as checkInsApi from "../api/checkins-api";
import { CheckInControl } from "./check-in-control";

vi.mock("../api/checkins-api");

const done: CheckIn = {
  id: "ci1",
  date: "2026-11-25",
  message: null,
  isBackdated: false,
  hasPhoto: false,
  editedAt: null,
  createdAt: "2026-11-24T23:58:00Z", // 06:58 in Bangkok
};

let restore: (() => void) | undefined;
afterEach(() => {
  vi.useRealTimers();
  cleanup();
  vi.resetAllMocks();
  restore?.();
  restore = undefined;
});

const burst = () => screen.queryByTestId("celebration-burst");
const doneChip = () => screen.getByRole("button", { name: /ทำแล้ว เมื่อ 06:58 น./ });

/** Checks in through the sheet; resolves once the sheet has saved and closed. */
async function checkInThroughSheet(onChanged = vi.fn()) {
  vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
    today: "2026-11-25",
    checkIn: null,
    yesterday: { date: "2026-11-24", canBackdate: false, checkIn: null },
  });
  const ui = (checkIn: CheckIn | null) => (
    <CheckInControl clubId="c1" checkIn={checkIn} onChanged={onChanged} onOpen={() => undefined} />
  );
  const view = renderWithProviders(ui(null));
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
  const dialog = await screen.findByRole("dialog", { name: "Check-in วันนี้" });
  await within(dialog).findByText("พ. 25 พ.ย. 2569");
  await user.click(within(dialog).getByRole("button", { name: "✓ Check-in" }));
  return { ...view, ui, onChanged, user };
}

describe("M1: checking in (PRD 7.1)", () => {
  it("plays after a save: the new ✅ pops and 🎉 floats up", async () => {
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(done);
    const { rerender, ui, onChanged } = await checkInThroughSheet();
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    expect(burst()).toBeNull(); // nothing is shown until the data says it is saved
    rerender(ui(done));
    expect(doneChip().className).toContain("animate-pop");
    expect(burst()?.textContent).toContain("🎉");
  });

  it("plays on the home card's box too", async () => {
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(done);
    vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
      today: "2026-11-25",
      checkIn: null,
      yesterday: { date: "2026-11-24", canBackdate: false, checkIn: null },
    });
    const ui = (checkIn: CheckIn | null) => (
      <CheckInControl clubId="c1" checkIn={checkIn} onChanged={vi.fn()} block />
    );
    const { rerender } = renderWithProviders(ui(null));
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "✓ Check-in วันนี้" }));
    const dialog = await screen.findByRole("dialog");
    await within(dialog).findByText("พ. 25 พ.ย. 2569");
    await user.click(within(dialog).getByRole("button", { name: "✓ Check-in" }));
    await vi.waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
    rerender(ui(done));
    const box = screen.getByText(/ทำแล้ว เมื่อ 06:58 น./).closest("div[class*='bg-success-soft']");
    expect(box?.className).toContain("animate-pop");
    expect(burst()).not.toBeNull();
  });

  it("does not play when the save fails", async () => {
    vi.mocked(checkInsApi.createCheckIn).mockRejectedValue(
      makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด"),
    );
    const { rerender, ui } = await checkInThroughSheet();
    expect(await screen.findByRole("alert")).toBeTruthy();
    // Checked in from another tab meanwhile: it appears without the celebration.
    rerender(ui(done));
    expect(doneChip().className).not.toContain("animate-pop");
    expect(burst()).toBeNull();
  });

  it("does not play for a check-in that was already there when the page opened", () => {
    renderWithProviders(
      <CheckInControl clubId="c1" checkIn={done} onChanged={vi.fn()} onOpen={() => undefined} />,
    );
    expect(doneChip().className).not.toContain("animate-pop");
    expect(burst()).toBeNull();
  });

  it("leaves out the motion when the OS asks for less (PRD 7.1)", async () => {
    restore = mockReducedMotion(true);
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(done);
    const { rerender, ui, onChanged } = await checkInThroughSheet();
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    rerender(ui(done));
    expect(doneChip().textContent).toContain("✅ ทำแล้ว เมื่อ 06:58 น.");
    expect(doneChip().className).not.toContain("animate-pop");
    expect(burst()).toBeNull();
  });

  it("ends within 1.2 seconds and leaves no timer behind", async () => {
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(done);
    const { rerender, ui, onChanged, unmount } = await checkInThroughSheet();
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    vi.useFakeTimers();
    rerender(ui(done));
    expect(burst()).not.toBeNull();
    act(() => {
      vi.advanceTimersByTime(1200);
    });
    expect(burst()).toBeNull();
    expect(doneChip().className).not.toContain("animate-pop");
    unmount();
    expect(vi.getTimerCount()).toBe(0);
  });

  it("clears its timer when unmounted mid-celebration", async () => {
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(done);
    const { rerender, ui, onChanged, unmount } = await checkInThroughSheet();
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    vi.useFakeTimers();
    rerender(ui(done));
    unmount();
    expect(vi.getTimerCount()).toBe(0);
  });

  it("does not restart the timer when a refetch gives a new check-in object", async () => {
    vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(done);
    const { rerender, ui, onChanged } = await checkInThroughSheet();
    await vi.waitFor(() => {
      expect(onChanged).toHaveBeenCalled();
    });
    vi.useFakeTimers();
    rerender(ui(done));
    act(() => {
      vi.advanceTimersByTime(700);
    });
    expect(burst()).not.toBeNull();
    rerender(ui({ ...done })); // same check-in, fresh object from a refetch
    act(() => {
      vi.advanceTimersByTime(500);
    });
    expect(burst()).toBeNull(); // 700 + 500 = 1200 since it first showed
  });
});
