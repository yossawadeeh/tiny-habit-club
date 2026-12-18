// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { ClubPresence } from "@/hooks/use-club-presence";
import { mockReducedMotion } from "@/test-utils";
import type { PeriodProgress } from "@/types/progress";
import type { ClubProgress, MemberSummary } from "../api/progress-api";
import { GoalBox } from "./goal-box";

// M4 (goal reached) and M6 (someone comes online) in the goal box, PRD 7.1.

const ton: MemberSummary = { id: "u2", displayName: "ต้น", avatarUrl: null, isMe: false };
const fan: MemberSummary = { id: "u3", displayName: "แฟน", avatarUrl: null, isMe: false };

const prog = (count: number): PeriodProgress => ({
  goalType: "weekly",
  count,
  target: 3,
  missing: Math.max(0, 3 - count),
  daysLeft: 4,
  reached: count >= 3,
  badge: count >= 3 ? "reached" : "",
  checkedInToday: false,
  streak: { current: 1, longest: 1, goalType: "weekly" },
});

const progressOf = (tonCount: number): ClubProgress => ({
  today: "2026-11-25",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-15" },
  periodEnd: "2026-11-28",
  daysLeft: 4,
  memberCount: 2,
  reachedCount: tonCount >= 3 ? 1 : 0,
  checkedIn: [],
  notCheckedIn: [],
  members: [
    { member: ton, progress: prog(tonCount) },
    { member: fan, progress: prog(0) },
  ],
  longestStreak: null,
});

const presence = (online: string[], ready = true): ClubPresence => ({
  ready,
  members: new Map(online.map((id) => [id, { online: true, lastSeenAt: null }])),
});

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restore?.();
  restore = undefined;
});

const row = (name: string) => {
  const li = screen.getByText(name, { selector: "span.truncate" }).closest("li");
  if (!li) throw new Error("row not found");
  return li;
};
const dots = () => [...document.querySelectorAll("[data-online-dot]")];

describe("M4: the goal is reached (PRD 7.1)", () => {
  it("pops the 🎉 when the count reaches the goal, and the bar is green", () => {
    const { rerender } = render(<GoalBox progress={progressOf(2)} />);
    expect(row("ต้น").querySelector(".animate-pop")).toBeNull();
    rerender(<GoalBox progress={progressOf(3)} />);
    expect(row("ต้น").querySelector(".animate-pop")?.textContent).toContain("🎉");
    expect(row("ต้น").querySelector(".bg-success")).not.toBeNull();
    expect(row("ต้น").querySelector(".transition-\\[width\\,background-color\\]")).not.toBeNull();
  });

  it("does not pop what is already reached when the page opens", () => {
    render(<GoalBox progress={progressOf(3)} />);
    expect(row("ต้น").textContent).toContain("🎉");
    expect(document.querySelector(".animate-pop")).toBeNull();
  });

  it("does not pop under reduced motion, the badge still shows", () => {
    restore = mockReducedMotion(true);
    const { rerender } = render(<GoalBox progress={progressOf(2)} />);
    rerender(<GoalBox progress={progressOf(3)} />);
    expect(row("ต้น").textContent).toContain("🎉");
    expect(document.querySelector(".animate-pop")).toBeNull();
  });

  it("keeps the 🎉 decoration out of the accessibility tree", () => {
    render(<GoalBox progress={progressOf(3)} />);
    expect(row("ต้น").querySelector("[aria-hidden='true']")?.textContent).toContain("🎉");
  });
});

describe("M6: the online dot (PRD 7.1)", () => {
  it("blinks for someone who comes online after the first snapshot", () => {
    const { rerender } = render(<GoalBox progress={progressOf(1)} presence={presence(["u2"])} />);
    expect(dots()).toHaveLength(1);
    expect(dots()[0]?.className).not.toContain("animate-blink");
    rerender(<GoalBox progress={progressOf(1)} presence={presence(["u2", "u3"])} />);
    expect(row("แฟน").querySelector("[data-online-dot]")?.className).toContain("animate-blink");
    expect(row("ต้น").querySelector("[data-online-dot]")?.className).not.toContain("animate-blink");
    expect(row("แฟน").querySelector("[data-online-dot]")?.getAttribute("aria-hidden")).toBe("true");
  });

  it("does not blink for the first snapshot, who was online before it arrived", () => {
    const { rerender } = render(
      <GoalBox progress={progressOf(1)} presence={presence([], false)} />,
    );
    rerender(<GoalBox progress={progressOf(1)} presence={presence(["u2", "u3"])} />);
    expect(dots()).toHaveLength(2);
    expect(document.querySelector(".animate-blink")).toBeNull();
  });

  it("does not blink under reduced motion", () => {
    restore = mockReducedMotion(true);
    const { rerender } = render(<GoalBox progress={progressOf(1)} presence={presence(["u2"])} />);
    rerender(<GoalBox progress={progressOf(1)} presence={presence(["u2", "u3"])} />);
    expect(dots()).toHaveLength(2);
    expect(document.querySelector(".animate-blink")).toBeNull();
  });
});
