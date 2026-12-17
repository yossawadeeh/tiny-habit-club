// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import type { CheckIn } from "@/types/check-in";
import * as checkInsApi from "../api/checkins-api";
import { CheckInDialog } from "./check-in-dialog";

vi.mock("../api/checkins-api");

const saved: CheckIn = {
  id: "ci1",
  date: "2026-11-25",
  message: null,
  isBackdated: false,
  hasPhoto: false,
  editedAt: null,
  createdAt: "2026-11-24T23:58:00Z",
};

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

async function save(created: CheckIn) {
  vi.mocked(checkInsApi.getTodayCheckIn).mockResolvedValue({
    today: "2026-11-25",
    checkIn: null,
    yesterday: { date: "2026-11-24", canBackdate: false, checkIn: null },
  });
  vi.mocked(checkInsApi.createCheckIn).mockResolvedValue(created);
  const onCreated = vi.fn();
  const onChanged = vi.fn();
  renderWithProviders(
    <CheckInDialog clubId="c1" onClose={vi.fn()} onChanged={onChanged} onCreated={onCreated} />,
  );
  const dialog = await screen.findByRole("dialog", { name: "Check-in วันนี้" });
  await within(dialog).findByText("พ. 25 พ.ย. 2569");
  await userEvent.setup().click(within(dialog).getByRole("button", { name: "✓ Check-in" }));
  await vi.waitFor(() => {
    expect(onChanged).toHaveBeenCalled();
  });
  return onCreated;
}

describe("CheckInDialog onCreated (M1 starts here)", () => {
  it("is called after a normal save", async () => {
    expect((await save(saved)).mock.calls).toHaveLength(1);
  });

  it("is not called when the save lands on yesterday after midnight ([C #43])", async () => {
    expect((await save({ ...saved, isBackdated: true })).mock.calls).toHaveLength(0);
  });
});
