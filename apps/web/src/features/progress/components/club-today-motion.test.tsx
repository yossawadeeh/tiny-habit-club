// @vitest-environment jsdom
import { act, cleanup, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { mockReducedMotion, renderWithProviders } from "@/test-utils";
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

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
  restore?.();
  restore = undefined;
});

const after: ClubProgress = {
  ...base,
  reachedCount: 2,
  checkedIn: [
    ...base.checkedIn,
    { member: mind, checkIn: checkIn("c3", "2026-11-25T02:00:00Z"), overGoal: false },
  ],
  notCheckedIn: [june],
  members: base.members.map((m) =>
    m.member.id === "u1"
      ? {
          member: mind,
          progress: prog(2, {
            checkedInToday: true,
            streak: { current: 3, longest: 4, goalType: "weekly" },
          }),
        }
      : m,
  ),
};

function today() {
  const section = screen
    .getByRole("heading", { level: 2, name: "☀️ วันนี้ของ Club" })
    .closest("section");
  if (!section) throw new Error("section not found");
  return section;
}
const doneRow = (name: string) =>
  within(today())
    .getByText(new RegExp(`^${name}`), { selector: "span.truncate" })
    .closest("li");

async function showThenUpdate(next: ClubProgress) {
  vi.mocked(progressApi.getClubProgress).mockResolvedValueOnce(base).mockResolvedValueOnce(next);
  const { client } = renderWithProviders(<ClubToday clubId="c" />);
  await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
  await act(() => client.invalidateQueries({ queryKey: progressKeys.all }));
  await screen.findByText("ทำแล้ว เมื่อ 09:00 น.");
}

describe("M3 and M1: today's status (PRD 7.1)", () => {
  it("does not animate what is there when the page opens", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(base);
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    expect(doneRow("ต้น")?.className).not.toContain("animate-pop");
    expect(document.querySelector(".animate-bump")).toBeNull();
  });

  it("pops the member who moved to ทำแล้ว and counts the numbers up", async () => {
    await showThenUpdate(after);
    expect(doneRow("มายด์")?.className).toContain("animate-pop");
    expect(doneRow("ต้น")?.className).not.toContain("animate-pop");
    const count = screen.getByTestId("today-checked-in-count");
    expect(count.textContent).toContain("3/4 คน");
    expect(count.querySelector(".animate-bump")?.textContent).toBe("3");
    // My streak card: the number of check-ins this week and my streak count up.
    const streak = screen.getByRole("heading", { name: "🔥 Streak" }).closest("section");
    const bumped = [...(streak?.querySelectorAll(".animate-bump") ?? [])].map((e) => e.textContent);
    expect(bumped).toEqual(["3", "2"]);
  });

  it("leaves the bar to transition its width only (no layout-heavy extras)", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(base);
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    const bar = today().querySelector("[aria-hidden='true'] > div");
    expect(bar?.className).toContain("transition-[width]");
  });

  it("only changes the values when the OS asks for less motion", async () => {
    restore = mockReducedMotion(true);
    await showThenUpdate(after);
    expect(doneRow("มายด์")).not.toBeNull();
    expect(doneRow("มายด์")?.className).not.toContain("animate-pop");
    expect(document.querySelector(".animate-bump")).toBeNull();
    expect(screen.getByTestId("today-checked-in-count").textContent).toContain("3/4 คน");
  });

  it("bumps the member counts and streaks on my row only; the shared count bumps for all", async () => {
    const next: ClubProgress = {
      ...after,
      members: after.members.map((m) =>
        m.member.id === "u2"
          ? {
              member: ton,
              progress: prog(3, {
                checkedInToday: true,
                streak: { current: 3, longest: 4, goalType: "weekly" },
              }),
            }
          : m,
      ),
    };
    await showThenUpdate(next);
    const rows = within(screen.getByRole("list", { name: "ความคืบหน้าสัปดาห์นี้ของสมาชิก" })).getAllByRole(
      "listitem",
    );
    const rowOf = (name: RegExp) => {
      const row = rows.find((r) => name.test(r.textContent));
      if (!row) throw new Error("row not found");
      return row;
    };
    expect(rowOf(/ต้น/).querySelector(".animate-bump")).toBeNull();
    expect(rowOf(/มายด์/).querySelectorAll(".animate-bump")).toHaveLength(2);
    const goal = screen.getByRole("heading", { name: /เป้าสัปดาห์นี้/ }).closest("section");
    expect(goal?.textContent).toContain("2/4");
    expect(goal?.querySelector(":scope > div .animate-bump")?.textContent).toBe("2");
  });
});
