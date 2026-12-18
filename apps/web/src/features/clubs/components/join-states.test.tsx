// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";
import * as clubsApi from "../api/clubs-api";
import type { Club, InvitePreview } from "../api/clubs-api";
import { JoinClub } from "./join-club";

vi.mock("../api/clubs-api");

const club: Club = {
  id: "c1",
  name: "วิ่งเช้า 3 กม.",
  description: null,
  emoji: "🏃",
  role: "member",
  memberCount: 6,
  maxMembers: 30,
  startDate: "2026-11-01",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-01" },
  pendingGoal: null,
  inviteToken: "tok123",
  today: "2026-11-25",
  myCheckIn: null,
};

const preview: InvitePreview = {
  name: "วิ่งเช้า 3 กม.",
  emoji: "🏃",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-01" },
  memberCount: 5,
  maxMembers: 30,
  isFull: false,
  isMember: false,
  clubId: null,
};

function Routed({ signedIn }: { signedIn: boolean }) {
  return (
    <Routes>
      <Route
        path="/join/:token"
        element={<JoinClub token="tok123" signedIn={signedIn} autoJoin={false} />}
      />
      <Route path="/clubs/:id" element={<p>club page</p>} />
    </Routes>
  );
}

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("join page states (PRD 6.2)", () => {
  it("shows a skeleton while the invite loads", () => {
    vi.mocked(clubsApi.previewInvite).mockReturnValue(new Promise(() => undefined));
    renderWithProviders(<Routed signedIn />, { path: "/join/tok123" });
    expect(screen.getByLabelText("กำลังโหลด").getAttribute("aria-busy")).toBe("true");
  });

  it("offers a retry when the invite could not be loaded for another reason than the link", async () => {
    vi.mocked(clubsApi.previewInvite).mockRejectedValueOnce(new Error("offline"));
    renderWithProviders(<Routed signedIn={false} />, { path: "/join/tok123" });
    expect(await screen.findByRole("button", { name: "ลองใหม่" })).toBeTruthy();
    vi.mocked(clubsApi.previewInvite).mockResolvedValue(preview);
    await userEvent.setup().click(screen.getByRole("button", { name: "ลองใหม่" }));
    expect(await screen.findByRole("heading", { name: "🏃 วิ่งเช้า 3 กม." })).toBeTruthy();
  });

  it("gives no retry for a link that does not work: trying again cannot help", async () => {
    vi.mocked(clubsApi.previewInvite).mockRejectedValue(
      makeApiError(404, "INVITE_INVALID", "ลิงก์นี้ใช้ไม่ได้ ขอลิงก์ใหม่จากเพื่อน"),
    );
    renderWithProviders(<Routed signedIn={false} />, { path: "/join/tok123" });
    expect(await screen.findByRole("heading", { name: "ลิงก์นี้ใช้ไม่ได้ ขอลิงก์ใหม่จากเพื่อน" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "ลองใหม่" })).toBeNull();
  });

  it("tells the joiner with a toast", async () => {
    vi.mocked(clubsApi.previewInvite).mockResolvedValue(preview);
    vi.mocked(clubsApi.joinClub).mockResolvedValue(club);
    renderWithProviders(<Routed signedIn />, { path: "/join/tok123" });
    await userEvent.setup().click(await screen.findByRole("button", { name: "เข้าร่วม" }));
    expect(await screen.findByText("club page")).toBeTruthy();
    expect((await screen.findByRole("status")).textContent).toBe("เข้าร่วม Club แล้ว");
  });
});
