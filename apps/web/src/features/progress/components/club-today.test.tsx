// @vitest-environment jsdom
import { act, cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import type { PeriodProgress } from "@/types/progress";
import * as progressApi from "../api/progress-api";
import type { ClubProgress, MemberSummary } from "../api/progress-api";
import { progressKeys } from "../api/use-progress";
import { ClubToday } from "./club-today";

vi.mock("../api/progress-api");

const member = (id: string, displayName: string, isMe = false): MemberSummary => ({
  id,
  displayName,
  avatarUrl: null,
  isMe,
});
const mind = member("u1", "มายด์", true);
const ton = member("u2", "ต้น");
const fan = member("u3", "แฟน");
const june = member("u4", "จูน");

const prog = (count: number, extra: Partial<PeriodProgress> = {}): PeriodProgress => ({
  goalType: "weekly",
  count,
  target: 3,
  missing: Math.max(0, 3 - count),
  daysLeft: 4,
  reached: count >= 3,
  badge: "",
  checkedInToday: false,
  streak: { current: 2, longest: 4, goalType: "weekly" },
  ...extra,
});

const checkIn = (id: string, createdAt: string, hasPhoto = false) => ({
  id,
  date: "2026-11-25",
  message: null,
  isBackdated: false,
  hasPhoto,
  editedAt: null,
  createdAt,
});

const base: ClubProgress = {
  today: "2026-11-25",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-15" },
  periodEnd: "2026-11-28",
  daysLeft: 4,
  memberCount: 4,
  reachedCount: 1,
  checkedIn: [
    { member: ton, checkIn: checkIn("c1", "2026-11-24T23:31:00Z", true), overGoal: true },
    { member: fan, checkIn: checkIn("c2", "2026-11-24T23:58:00Z"), overGoal: false },
  ],
  notCheckedIn: [june, mind],
  members: [
    { member: june, progress: prog(0, { badge: "not_started" }) },
    { member: mind, progress: prog(1, { badge: "at_risk" }) },
    { member: ton, progress: prog(2, { checkedInToday: true }) },
    { member: fan, progress: prog(3, { badge: "reached", checkedInToday: true }) },
  ],
  longestStreak: { member: fan, longest: 9, goalType: "weekly" },
};

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

function card(name: RegExp | string) {
  const heading = screen.getByRole("heading", { level: 2, name });
  const section = heading.closest("section");
  if (!section) throw new Error("section not found");
  return section;
}

describe("club today", () => {
  it("shows a loading state", () => {
    vi.mocked(progressApi.getClubProgress).mockReturnValue(new Promise(() => undefined));
    renderWithProviders(<ClubToday clubId="c" />);
    expect(screen.getByLabelText("กำลังโหลดสถานะวันนี้").getAttribute("aria-busy")).toBe("true");
  });

  it("shows an error with a retry that loads again", async () => {
    vi.mocked(progressApi.getClubProgress)
      .mockRejectedValueOnce(makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด"))
      .mockResolvedValueOnce(base);
    renderWithProviders(<ClubToday clubId="c" />);
    expect((await screen.findByRole("alert")).textContent).toContain("โหลดสถานะวันนี้ไม่สำเร็จ");
    await userEvent.setup().click(screen.getByRole("button", { name: "ลองใหม่" }));
    expect(await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" })).toBeTruthy();
  });

  it("shows who checked in today with the time, and who hasn't", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(base);
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    const today = card("☀️ วันนี้ของ Club");
    expect(today.textContent).toContain("2/4 คน");
    expect(today.textContent).toContain("ทำแล้ววันนี้");
    expect(today.textContent).toContain("ต้นทำแล้ว เมื่อ 06:31 น.");
    expect(today.textContent).toContain("แฟนทำแล้ว เมื่อ 06:58 น.");
    // US-6.1 AC3: only the check-in past the week's goal says so.
    expect(today.textContent).toContain("ต้นทำแล้ว เมื่อ 06:31 น. · เกินเป้า ✨");
    expect(today.textContent.match(/เกินเป้า/g)).toHaveLength(1);
    expect(within(today).getByRole("img", { name: "จูน" })).toBeTruthy();
    expect(within(today).getByRole("img", { name: "มายด์" })).toBeTruthy();
    // [C #57]: no goal chip at the bottom of the card; the goal box has it all.
    expect(today.textContent).not.toContain("ถึงเป้า");
    expect(today.textContent).not.toContain("เหลือ");
    expect(card("🎯 เป้าสัปดาห์นี้").textContent).toContain("เหลือ 4 วัน");
  });

  it("lays the four cards out in the order today, goal, calendar, streak (Layout B pairs, C #57)", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(base);
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { name: "🎯 เป้าสัปดาห์นี้" });
    const titles = screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent);
    expect(titles).toEqual([
      "☀️ วันนี้ของ Club",
      "🎯 เป้าสัปดาห์นี้",
      expect.stringContaining("ปฏิทินของฉัน"),
      expect.stringContaining("Streak"),
    ]);
  });

  it("opens the full photo from a thumbnail", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(base);
    renderWithProviders(<ClubToday clubId="c" />);
    await userEvent
      .setup()
      .click(await screen.findByRole("button", { name: "ดูรูป Check-in ของ ต้น" }));
    const viewer = screen.getByRole("dialog", { name: "ดูรูป Check-in" });
    expect(
      within(viewer).getByRole("img", { name: "รูป Check-in เต็มจอ" }).getAttribute("src"),
    ).toContain("/clubs/c/check-ins/c1/photo");
    expect(screen.queryByRole("button", { name: "ดูรูป Check-in ของ แฟน" })).toBeNull();
  });

  it("lists each member's progress in the order the server sends, with badges and streaks", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(base);
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { name: "🎯 เป้าสัปดาห์นี้" });
    const box = card("🎯 เป้าสัปดาห์นี้");
    expect(box.textContent).toContain("อย่างน้อย 3 ครั้ง · เหลือ 4 วัน");
    expect(box.textContent).toContain("1/4คนถึงเป้าแล้ว");
    expect(box.textContent).toContain("👀 1 คนยังไม่เริ่ม");
    const rows = within(box)
      .getAllByRole("listitem")
      .map((li) => li.textContent);
    expect(rows).toEqual([
      expect.stringContaining("จูน👀 ยังไม่เริ่ม 0/3"),
      expect.stringContaining("มายด์ (คุณ)⚠️ เสี่ยงไม่ถึงเป้า 1/3"),
      expect.stringContaining("ต้น2/3"),
      expect.stringContaining("แฟน🎉 ถึงเป้าแล้ว 3/3"),
    ]);
    expect(rows[0]).toContain("Streak 2 สัปดาห์");
  });

  it("names the period after the goal type", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue({
      ...base,
      goal: { type: "daily", target: 1, effectiveFrom: "2026-11-15" },
    });
    renderWithProviders(<ClubToday clubId="c" />);
    expect(await screen.findByRole("heading", { name: "🎯 เป้าวันนี้" })).toBeTruthy();
    // [C #57]: the goal box stays for a daily goal, the today card has no goal chip.
    expect(card("🎯 เป้าวันนี้").textContent).toContain("1/4คนถึงเป้าแล้ว");
    expect(card("☀️ วันนี้ของ Club").textContent).not.toContain("ถึงเป้า");
    expect(card("☀️ วันนี้ของ Club").textContent).not.toContain("เหลือ");
  });

  it("says so when nobody has checked in yet", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue({
      ...base,
      reachedCount: 0,
      checkedIn: [],
      notCheckedIn: [june, mind, ton, fan],
    });
    renderWithProviders(<ClubToday clubId="c" />);
    expect(await screen.findByText("ยังไม่มีใครทำวันนี้ เป็นคนแรกเลย!")).toBeTruthy();
    expect(card("☀️ วันนี้ของ Club").textContent).toContain("0/4 คน");
  });

  it("shows my check-in once the page refreshes the progress", async () => {
    vi.mocked(progressApi.getClubProgress)
      .mockResolvedValueOnce(base)
      .mockResolvedValueOnce({
        ...base,
        checkedIn: [
          ...base.checkedIn,
          { member: mind, checkIn: checkIn("c3", "2026-11-25T02:00:00Z"), overGoal: false },
        ],
        notCheckedIn: [june],
      });
    const { client } = renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByText("ทำแล้ว เมื่อ 06:58 น.");
    await act(() => client.invalidateQueries({ queryKey: progressKeys.all }));
    expect(await screen.findByText("ทำแล้ว เมื่อ 09:00 น.")).toBeTruthy();
    expect(card("☀️ วันนี้ของ Club").textContent).toContain("3/4 คน");
  });
});
