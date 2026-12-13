// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import { ClubList } from "./club-list";
import { CreateClubForm } from "./create-club-form";
import * as clubsApi from "../api/clubs-api";
import type { Club } from "../api/clubs-api";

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

describe("Home club list", () => {
  it("shows a card per club with its goal", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [club], maxClubs: 20 });
    renderWithProviders(<ClubList />);
    const heading = await screen.findByRole("heading", { name: /วิ่งเช้า 3 กม\./ });
    const card = heading.closest("section");
    if (!card) throw new Error("card not found");
    expect(card.textContent).toContain("อย่างน้อย 3 ครั้ง/สัปดาห์");
    expect(within(card).getByRole("link", { name: "ดู Club" }).getAttribute("href")).toBe(
      "/clubs/c1",
    );
  });

  it("shows the action the page passes for each card", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [club], maxClubs: 20 });
    renderWithProviders(
      <ClubList renderAction={(c) => <button type="button">check in {c.name}</button>} />,
    );
    expect(await screen.findByRole("button", { name: "check in วิ่งเช้า 3 กม." })).toBeTruthy();
  });

  it("invites the user to create a first club when there are none", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [], maxClubs: 20 });
    renderWithProviders(<ClubList />);
    expect(await screen.findByRole("heading", { name: "ยังไม่มี Club เลย" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "＋ สร้าง Club แรก" }).getAttribute("href")).toBe(
      "/clubs/new",
    );
  });

  it("shows an error with a retry", async () => {
    vi.mocked(clubsApi.listClubs).mockRejectedValue(makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด"));
    renderWithProviders(<ClubList />);
    expect((await screen.findByRole("alert")).textContent).toContain("โหลดรายการ Club ไม่สำเร็จ");
    expect(screen.getByRole("button", { name: "ลองใหม่" })).toBeTruthy();
  });
});

describe("create club form", () => {
  it("sends the chosen emoji, name and goal", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [], maxClubs: 20 });
    vi.mocked(clubsApi.createClub).mockResolvedValue(club);
    const onCreated = vi.fn();
    renderWithProviders(<CreateClubForm onCreated={onCreated} />);
    const user = userEvent.setup();

    await user.click(screen.getByRole("radio", { name: "วิ่ง" }));
    await user.type(screen.getByLabelText("Habit ที่จะทำ (ชื่อ Club)"), "วิ่งเช้า 3 กม.");
    await user.click(screen.getByRole("radio", { name: "🗓️ ต่อเดือน" }));
    await user.click(screen.getByRole("button", { name: "เพิ่ม" }));
    await user.click(screen.getByRole("button", { name: "🚀 สร้าง Club" }));

    await vi.waitFor(() => {
      expect(onCreated.mock.calls[0]?.[0]).toEqual(club);
    });
    expect(vi.mocked(clubsApi.createClub).mock.calls[0]?.[0]).toEqual({
      emoji: "🏃",
      name: "วิ่งเช้า 3 กม.",
      description: "",
      goalType: "monthly",
      goalTarget: 4,
    });
  });

  it("updates the preview card while typing", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [], maxClubs: 20 });
    renderWithProviders(<CreateClubForm onCreated={vi.fn()} />);
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("Habit ที่จะทำ (ชื่อ Club)"), "อ่านหนังสือ");
    await user.click(screen.getByRole("radio", { name: "☀️ ทุกวัน" }));

    const preview = screen.getByRole("complementary", { name: "ตัวอย่างการ์ด" });
    expect(preview.textContent).toContain("🌱 อ่านหนังสือ");
    expect(preview.textContent).toContain("🎯 ทุกวัน");
    expect(screen.queryByRole("button", { name: "เพิ่ม" })).toBeNull();
  });

  it("does not go above 7 per week", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [], maxClubs: 20 });
    renderWithProviders(<CreateClubForm onCreated={vi.fn()} />);
    const user = userEvent.setup();
    const plus = screen.getByRole("button", { name: "เพิ่ม" });
    for (let i = 0; i < 6; i++) await user.click(plus);
    expect(screen.getByLabelText("จำนวนครั้ง").textContent).toBe("7");
    expect(plus.hasAttribute("disabled")).toBe(true);
  });

  it("shows the server message when the club limit is reached", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [], maxClubs: 20 });
    vi.mocked(clubsApi.createClub).mockRejectedValue(
      makeApiError(409, "CLUB_LIMIT", "คุณเป็นสมาชิกครบ 20 Club แล้ว"),
    );
    renderWithProviders(<CreateClubForm onCreated={vi.fn()} />);
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("Habit ที่จะทำ (ชื่อ Club)"), "x");
    await user.click(screen.getByRole("button", { name: "🚀 สร้าง Club" }));
    expect((await screen.findByRole("alert")).textContent).toContain("ครบ 20 Club");
  });
});
