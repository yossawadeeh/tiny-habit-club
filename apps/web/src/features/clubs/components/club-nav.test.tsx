// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";
import * as clubsApi from "../api/clubs-api";
import type { Club } from "../api/clubs-api";
import { ClubNav } from "./club-nav";

vi.mock("../api/clubs-api");

const club: Club = {
  id: "c1",
  name: "วิ่งเช้า 3 กม.",
  description: null,
  emoji: "🏃",
  role: "owner",
  memberCount: 1,
  maxMembers: 30,
  startDate: "2026-11-25",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-25" },
  pendingGoal: null,
  inviteToken: "tok123",
  today: "2026-11-25",
  myCheckIn: null,
};

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("sidebar club list states (PRD 6.2)", () => {
  it("shows a skeleton while the list loads, not an empty sidebar", () => {
    vi.mocked(clubsApi.listClubs).mockReturnValue(new Promise(() => undefined));
    renderWithProviders(<ClubNav />);
    expect(screen.getByLabelText("กำลังโหลดรายการ Club").getAttribute("aria-busy")).toBe("true");
  });

  it("lists the clubs once loaded", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [club], maxClubs: 20 });
    renderWithProviders(<ClubNav />);
    expect(await screen.findByRole("link", { name: /วิ่งเช้า 3 กม\./ })).toBeTruthy();
    expect(screen.queryByLabelText("กำลังโหลดรายการ Club")).toBeNull();
  });

  it("says it could not load and retries on request", async () => {
    vi.mocked(clubsApi.listClubs).mockRejectedValueOnce(
      makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด"),
    );
    renderWithProviders(<ClubNav />);
    expect((await screen.findByRole("alert")).textContent).toContain("โหลดรายการ Club ไม่สำเร็จ");
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [club], maxClubs: 20 });
    await userEvent.setup().click(screen.getByRole("button", { name: "ลองใหม่" }));
    expect(await screen.findByRole("link", { name: /วิ่งเช้า 3 กม\./ })).toBeTruthy();
  });
});
