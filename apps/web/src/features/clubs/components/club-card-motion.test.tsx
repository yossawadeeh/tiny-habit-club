// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import type { PeriodProgress } from "@/types/progress";
import type { Club } from "../api/clubs-api";
import { ClubCard } from "./club-card";

// M4 (PRD 7.1): the status chip pops and the bar is green when the goal is reached just now.

const prog = (count: number): PeriodProgress => ({
  goalType: "weekly",
  count,
  target: 3,
  missing: Math.max(0, 3 - count),
  daysLeft: 3,
  reached: count >= 3,
  badge: count >= 3 ? "reached" : "",
  checkedInToday: false,
  streak: { current: 1, longest: 1, goalType: "weekly" },
});

const club = (count: number): Club =>
  ({
    id: "c1",
    name: "วิ่งเช้า",
    emoji: "🏃",
    goal: { type: "weekly", target: 3 },
    myProgress: prog(count),
  }) as unknown as Club;

const ui = (count: number) => (
  <MemoryRouter>
    <ClubCard club={club(count)} />
  </MemoryRouter>
);

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restore?.();
  restore = undefined;
});

const chip = () => screen.getByText(/ถึงเป้าแล้ว/);

describe("ClubCard goal reached (PRD 7.1 M4)", () => {
  it("pops the 🎉 chip when the goal is reached just now", () => {
    const { rerender } = render(ui(2));
    rerender(ui(3));
    expect(chip().className).toContain("animate-pop");
    expect(document.querySelector(".bg-success")).not.toBeNull();
  });

  it("does not pop what is already reached when it opens", () => {
    render(ui(3));
    expect(chip().className).not.toContain("animate-pop");
  });

  it("does not pop under reduced motion", () => {
    restore = mockReducedMotion(true);
    const { rerender } = render(ui(2));
    rerender(ui(3));
    expect(chip().className).not.toContain("animate-pop");
  });
});
