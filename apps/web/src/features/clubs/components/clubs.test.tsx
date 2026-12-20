// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import { ClubList } from "./club-list";
import { ClubsLeftToday } from "./clubs-left-today";
import { CreateClubForm } from "./create-club-form";
import * as clubsApi from "../api/clubs-api";
import type { Club } from "../api/clubs-api";
import type { PeriodProgress } from "@/types/progress";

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

  it("keeps a lone club card at one column's width instead of stretching across the page", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [club], maxClubs: 20 });
    renderWithProviders(<ClubList />);
    const heading = await screen.findByRole("heading", { name: /วิ่งเช้า 3 กม\./ });
    const grid = heading.closest("section")?.parentElement;
    // auto-fill keeps the empty columns; auto-fit would collapse them and stretch the one card.
    expect(grid?.className).toContain("auto-fill");
    expect(grid?.className).not.toContain("auto-fit");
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
    expect(await screen.findByRole("heading", { name: "เริ่ม Habit แรกของคุณ" })).toBeTruthy();
    expect(screen.getByText("สร้าง Club แล้วชวนแฟนหรือเพื่อนมาทำด้วยกัน")).toBeTruthy();
    expect(screen.getByRole("link", { name: "สร้าง Club แรก" }).getAttribute("href")).toBe(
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

const mine: PeriodProgress = {
  goalType: "weekly",
  count: 1,
  target: 3,
  missing: 2,
  daysLeft: 4,
  reached: false,
  badge: "",
  checkedInToday: false,
  streak: { current: 5, longest: 7, goalType: "weekly" },
};

const withProgress = (over: Partial<Club> = {}): Club => ({
  ...club,
  memberCount: 5,
  checkedInCount: 3,
  myProgress: mine,
  ...over,
});

function cardOf(name: RegExp) {
  const card = screen.getByRole("heading", { name }).closest("section");
  if (!card) throw new Error("card not found");
  return card;
}

describe("Home card progress", () => {
  it("shows my progress this period, my streak with its unit and today's count", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [withProgress()], maxClubs: 20 });
    renderWithProviders(<ClubList />);
    await screen.findByRole("heading", { name: /วิ่งเช้า/ });
    const text = cardOf(/วิ่งเช้า/).textContent;
    expect(text).toContain("สัปดาห์นี้ของฉัน");
    expect(text).toContain("วันนี้ยังไม่ทำ");
    expect(text).toContain("1/3 ครั้ง");
    expect(text).toContain("🔥 Streak 5 สัปดาห์");
    expect(text).toContain("👥 วันนี้ทำแล้ว 3/5 คน");
  });

  it("marks a club at risk with the days left, even after today's check-in", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({
      clubs: [
        withProgress({
          myProgress: { ...mine, badge: "at_risk", daysLeft: 2, checkedInToday: true },
        }),
      ],
      maxClubs: 20,
    });
    renderWithProviders(<ClubList />);
    await screen.findByRole("heading", { name: /วิ่งเช้า/ });
    expect(cardOf(/วิ่งเช้า/).textContent).toContain("⚠️ เสี่ยง · เหลือ 2 วัน");
  });

  it.each([
    [{ checkedInToday: true }, "✓ วันนี้ทำแล้ว"],
    [{ badge: "failed" as const }, "❌ ไม่ถึงเป้ารอบนี้แล้ว"],
    [{ badge: "reached" as const, reached: true, count: 3 }, "🎉 ถึงเป้าแล้ว"],
  ])("shows the status chip %o", async (over, chip) => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({
      clubs: [withProgress({ myProgress: { ...mine, ...over } })],
      maxClubs: 20,
    });
    renderWithProviders(<ClubList />);
    await screen.findByRole("heading", { name: /วิ่งเช้า/ });
    expect(cardOf(/วิ่งเช้า/).textContent).toContain(chip);
  });

  it("shows the time of today's check-in", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({
      clubs: [
        withProgress({
          myCheckIn: {
            id: "ci1",
            date: "2026-11-25",
            message: null,
            isBackdated: false,
            hasPhoto: false,
            editedAt: null,
            createdAt: "2026-11-25T00:42:00Z",
          },
          myProgress: { ...mine, checkedInToday: true },
        }),
      ],
      maxClubs: 20,
    });
    renderWithProviders(<ClubList />);
    await screen.findByRole("heading", { name: /วิ่งเช้า/ });
    expect(cardOf(/วิ่งเช้า/).textContent).toContain("✓ ทำแล้ว เมื่อ 07:42 น.");
  });

  it("doesn't call a daily club at risk just because today isn't done yet", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({
      clubs: [
        withProgress({
          goal: { type: "daily", target: 1, effectiveFrom: "2026-11-25" },
          myProgress: { ...mine, goalType: "daily", target: 1, count: 0, badge: "at_risk" },
        }),
      ],
      maxClubs: 20,
    });
    renderWithProviders(<ClubList />);
    await screen.findByRole("heading", { name: /วิ่งเช้า/ });
    const text = cardOf(/วิ่งเช้า/).textContent;
    expect(text).toContain("วันนี้ยังไม่ทำ");
    expect(text).not.toContain("เสี่ยง");
  });

  it("uses the daily wording for a daily club", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({
      clubs: [
        withProgress({
          goal: { type: "daily", target: 1, effectiveFrom: "2026-11-25" },
          myProgress: {
            ...mine,
            goalType: "daily",
            target: 1,
            count: 0,
            streak: { current: 31, longest: 31, goalType: "daily" },
          },
        }),
      ],
      maxClubs: 20,
    });
    renderWithProviders(<ClubList />);
    await screen.findByRole("heading", { name: /วิ่งเช้า/ });
    const text = cardOf(/วิ่งเช้า/).textContent;
    expect(text).toContain("วันนี้ของฉัน");
    expect(text).toContain("🔥 Streak 31 วัน");
  });
});

describe("clubs left today", () => {
  it("counts the clubs I haven't checked in today", async () => {
    const done = withProgress({
      id: "c2",
      myProgress: { ...mine, checkedInToday: true },
    });
    vi.mocked(clubsApi.listClubs).mockResolvedValue({
      clubs: [withProgress(), done],
      maxClubs: 20,
    });
    renderWithProviders(<ClubsLeftToday />);
    expect(await screen.findByText("วันนี้เหลืออีก 1 Club ที่ยังไม่ได้ Check-in")).toBeTruthy();
  });

  it("cheers when every club is done", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({
      clubs: [withProgress({ myProgress: { ...mine, checkedInToday: true } })],
      maxClubs: 20,
    });
    renderWithProviders(<ClubsLeftToday />);
    expect(await screen.findByText("วันนี้ Check-in ครบทุก Club แล้ว 🎉")).toBeTruthy();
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
