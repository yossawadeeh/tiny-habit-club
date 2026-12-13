// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import { ClubSettings } from "./club-settings";
import { ClubHeader } from "./club-header";
import { PendingGoalBanner } from "./pending-goal-banner";
import * as clubsApi from "../api/clubs-api";
import type { Club } from "../api/clubs-api";

vi.mock("../api/clubs-api");

const club: Club = {
  id: "c1",
  name: "วิ่งเช้า 3 กม.",
  description: "วิ่งรอบสวน",
  emoji: "🏃",
  role: "owner",
  memberCount: 5,
  maxMembers: 30,
  startDate: "2026-11-01",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-01" },
  pendingGoal: null,
  inviteToken: "tok123",
  today: "2026-11-25",
  myCheckIn: null,
};

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("PendingGoalBanner", () => {
  it("states the start day in Thai format and the new goal (PRD 6.2)", () => {
    renderWithProviders(
      <PendingGoalBanner pending={{ type: "daily", target: 1, effectiveFrom: "2026-11-29" }} />,
    );
    expect(screen.getByRole("status").textContent).toBe(
      "🗓️ตั้งแต่ อา. 29 พ.ย. 2569 เป้าของ Club จะเปลี่ยนเป็น ☀️ ทุกวัน",
    );
  });
});

describe("ClubHeader", () => {
  it("shows settings only to the owner and the pending goal to everyone", () => {
    const pending = {
      ...club,
      role: "member" as const,
      pendingGoal: { type: "daily" as const, target: 1, effectiveFrom: "2026-11-29" },
    };
    renderWithProviders(<ClubHeader club={pending} />);
    expect(screen.queryByRole("link", { name: "⚙️ ตั้งค่า Club" })).toBeNull();
    expect(screen.getByRole("status").textContent).toContain("☀️ ทุกวัน");
  });
});

describe("ClubSettings", () => {
  it("saves name, description and emoji right away", async () => {
    vi.mocked(clubsApi.updateClub).mockResolvedValue({ ...club, name: "วิ่งเย็น" });
    renderWithProviders(<ClubSettings club={club} />);
    const user = userEvent.setup();
    const info = screen.getByRole("form", { name: "📝 ข้อมูล Club" });
    const name = within(info).getByLabelText("ชื่อ Club");
    await user.clear(name);
    await user.type(name, "วิ่งเย็น");
    await user.click(within(info).getByRole("radio", { name: "ปั่นจักรยาน" }));
    await user.click(within(info).getByRole("button", { name: "บันทึก" }));

    expect(await screen.findByText("บันทึกแล้ว")).toBeTruthy();
    expect(vi.mocked(clubsApi.updateClub).mock.calls[0]).toEqual([
      "c1",
      { name: "วิ่งเย็น", description: "วิ่งรอบสวน", emoji: "🚴" },
    ]);
  });

  it("sends a new goal and shows when it starts", async () => {
    vi.mocked(clubsApi.changeGoal).mockResolvedValue({
      ...club,
      pendingGoal: { type: "daily", target: 1, effectiveFrom: "2026-11-29" },
    });
    const { client } = renderWithProviders(<ClubSettings club={club} />);
    const user = userEvent.setup();
    const goal = screen.getByRole("region", { name: "🎯 เป้าหมาย" });
    expect(within(goal).getByRole<HTMLButtonElement>("button", { name: "บันทึกเป้า" }).disabled).toBe(
      true,
    );

    await user.click(within(goal).getByRole("radio", { name: "☀️ ทุกวัน" }));
    await user.click(within(goal).getByRole("button", { name: "บันทึกเป้า" }));

    await vi.waitFor(() => {
      expect(vi.mocked(clubsApi.changeGoal).mock.calls[0]).toEqual([
        "c1",
        { goalType: "daily", goalTarget: 1 },
      ]);
    });
    expect(client.getQueryData<Club>(["clubs", "detail", "c1"])?.pendingGoal?.effectiveFrom).toBe(
      "2026-11-29",
    );
  });

  it("shows the server error when a member tries to change the goal", async () => {
    vi.mocked(clubsApi.changeGoal).mockRejectedValue(
      makeApiError(403, "CLUB_OWNER_ONLY", "เฉพาะเจ้าของ Club เท่านั้นที่ทำได้"),
    );
    renderWithProviders(<ClubSettings club={club} />);
    const user = userEvent.setup();
    const goal = screen.getByRole("region", { name: "🎯 เป้าหมาย" });
    await user.click(within(goal).getByRole("button", { name: "เพิ่ม" }));
    await user.click(within(goal).getByRole("button", { name: "บันทึกเป้า" }));
    expect((await within(goal).findByRole("alert")).textContent).toContain("เฉพาะเจ้าของ Club");
  });
});
