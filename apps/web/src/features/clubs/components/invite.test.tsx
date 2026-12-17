// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import { ClubHeader } from "./club-header";
import { InviteLinkCard } from "./invite-link-card";
import { JoinClub } from "./join-club";
import * as clubsApi from "../api/clubs-api";
import type { Club, InvitePreview } from "../api/clubs-api";

vi.mock("../api/clubs-api");

const club: Club = {
  id: "c1",
  name: "วิ่งเช้า 3 กม.",
  description: null,
  emoji: "🏃",
  role: "member",
  memberCount: 5,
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

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

function JoinRoutes(props: { signedIn: boolean; autoJoin?: boolean }) {
  return (
    <Routes>
      <Route
        path="/join/:token"
        element={
          <JoinClub token="tok123" signedIn={props.signedIn} autoJoin={props.autoJoin ?? false} />
        }
      />
      <Route path="/clubs/:id" element={<p>club page</p>} />
    </Routes>
  );
}

describe("join page", () => {
  it("shows only the club's emoji, name, goal and member count to a guest", async () => {
    vi.mocked(clubsApi.previewInvite).mockResolvedValue(preview);
    renderWithProviders(<JoinRoutes signedIn={false} />, { path: "/join/tok123" });
    expect(await screen.findByRole("heading", { name: "🏃 วิ่งเช้า 3 กม." })).toBeTruthy();
    expect(screen.getByText("🎯 อย่างน้อย 3 ครั้ง/สัปดาห์")).toBeTruthy();
    expect(screen.getByText("👥 5/30")).toBeTruthy();
  });

  it("sends a guest to register/login and brings them back to join automatically", async () => {
    vi.mocked(clubsApi.previewInvite).mockResolvedValue(preview);
    renderWithProviders(<JoinRoutes signedIn={false} />, { path: "/join/tok123" });
    const back = encodeURIComponent("/join/tok123?auto=1");
    expect(
      (await screen.findByRole("link", { name: "✨ สมัครและเข้าร่วม" })).getAttribute("href"),
    ).toBe(`/register?next=${back}`);
    expect(screen.getByRole("link", { name: "มีบัญชีแล้ว — เข้าสู่ระบบ" }).getAttribute("href")).toBe(
      `/login?next=${back}`,
    );
    expect(clubsApi.joinClub).not.toHaveBeenCalled();
  });

  it("joins with one click when signed in, then opens the club", async () => {
    vi.mocked(clubsApi.previewInvite).mockResolvedValue(preview);
    vi.mocked(clubsApi.joinClub).mockResolvedValue(club);
    renderWithProviders(<JoinRoutes signedIn />, { path: "/join/tok123" });
    await userEvent.setup().click(await screen.findByRole("button", { name: "เข้าร่วม" }));
    expect(await screen.findByText("club page")).toBeTruthy();
    expect(vi.mocked(clubsApi.joinClub).mock.calls[0]?.[0]).toBe("tok123");
  });

  it("joins automatically after coming back from login", async () => {
    vi.mocked(clubsApi.previewInvite).mockResolvedValue(preview);
    vi.mocked(clubsApi.joinClub).mockResolvedValue(club);
    renderWithProviders(<JoinRoutes signedIn autoJoin />, { path: "/join/tok123" });
    expect(await screen.findByText("club page")).toBeTruthy();
    expect(clubsApi.joinClub).toHaveBeenCalledTimes(1);
  });

  it("opens the club right away for someone already in it", async () => {
    vi.mocked(clubsApi.previewInvite).mockResolvedValue({
      ...preview,
      isMember: true,
      clubId: "c1",
    });
    renderWithProviders(<JoinRoutes signedIn autoJoin />, { path: "/join/tok123" });
    expect(await screen.findByText("club page")).toBeTruthy();
    expect(clubsApi.joinClub).not.toHaveBeenCalled();
  });

  it("says the club is full and does not join", async () => {
    vi.mocked(clubsApi.previewInvite).mockResolvedValue({
      ...preview,
      isFull: true,
      memberCount: 30,
    });
    renderWithProviders(<JoinRoutes signedIn autoJoin />, { path: "/join/tok123" });
    expect((await screen.findByRole("alert")).textContent).toBe("Club นี้เต็มแล้ว");
    expect(screen.getByRole<HTMLButtonElement>("button", { name: "เข้าร่วม" }).disabled).toBe(true);
    expect(clubsApi.joinClub).not.toHaveBeenCalled();
  });

  it("shows one message for any link that no longer works", async () => {
    vi.mocked(clubsApi.previewInvite).mockRejectedValue(
      makeApiError(404, "INVITE_INVALID", "ลิงก์นี้ใช้ไม่ได้ ขอลิงก์ใหม่จากเพื่อน"),
    );
    renderWithProviders(<JoinRoutes signedIn={false} />, { path: "/join/tok123" });
    expect(await screen.findByRole("heading", { name: "ลิงก์นี้ใช้ไม่ได้ ขอลิงก์ใหม่จากเพื่อน" })).toBeTruthy();
  });

  it("shows the 20-club limit when joining is refused", async () => {
    vi.mocked(clubsApi.previewInvite).mockResolvedValue(preview);
    vi.mocked(clubsApi.joinClub).mockRejectedValue(
      makeApiError(409, "CLUB_LIMIT", "คุณเป็นสมาชิกครบ 20 Club แล้ว"),
    );
    renderWithProviders(<JoinRoutes signedIn />, { path: "/join/tok123" });
    await userEvent.setup().click(await screen.findByRole("button", { name: "เข้าร่วม" }));
    expect((await screen.findByRole("alert")).textContent).toContain("ครบ 20 Club");
  });
});

describe("invite link card", () => {
  it("lets any member copy the link", async () => {
    const user = userEvent.setup();
    renderWithProviders(<InviteLinkCard club={club} />);
    await user.click(screen.getByRole("button", { name: "คัดลอก" }));
    expect(await navigator.clipboard.readText()).toBe(`${window.location.origin}/join/tok123`);
    expect(await screen.findByText("คัดลอกลิงก์แล้ว")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "🔄 รีเซ็ตลิงก์" })).toBeNull();
  });

  it("asks the owner to confirm before resetting", async () => {
    vi.mocked(clubsApi.resetInvite).mockResolvedValue({
      ...club,
      role: "owner",
      inviteToken: "new456",
    });
    const user = userEvent.setup();
    renderWithProviders(<InviteLinkCard club={{ ...club, role: "owner" }} />);
    await user.click(screen.getByRole("button", { name: "🔄 รีเซ็ตลิงก์" }));
    expect(clubsApi.resetInvite).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: "ยืนยันรีเซ็ต" }));
    expect(await screen.findByText("รีเซ็ตลิงก์แล้ว ลิงก์เดิมใช้ไม่ได้แล้ว")).toBeTruthy();
    expect(vi.mocked(clubsApi.resetInvite).mock.calls[0]?.[0]).toBe("c1");
  });
});

describe("club header (Look D club.dc.html)", () => {
  it("shows the greeting, goal and member chips, and copies the invite link from 🔗", async () => {
    const user = userEvent.setup();
    renderWithProviders(
      <ClubHeader
        club={{ ...club, role: "owner" }}
        greeting="สวัสดีวันพุธ มายด์ 👋 · พ. 25 พ.ย. 2569"
        checkIn={<button type="button">✓ Check-in วันนี้</button>}
      />,
    );
    expect(screen.getByText("สวัสดีวันพุธ มายด์ 👋 · พ. 25 พ.ย. 2569")).toBeTruthy();
    expect(screen.getByRole("button", { name: "✓ Check-in วันนี้" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "ตั้งค่า Club" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "คัดลอก Invite Link" }));
    expect(await navigator.clipboard.readText()).toBe(`${window.location.origin}/join/tok123`);
    expect(await screen.findByText("คัดลอกลิงก์แล้ว")).toBeTruthy();
  });
});
