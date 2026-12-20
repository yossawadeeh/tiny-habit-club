// @vitest-environment jsdom
import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import type { ClubProgress } from "../api/progress-api";
import { TodayCard } from "./today-card";

// M16 (PRD 7.1, [C #70]): the club's big emoji in "วันนี้ของ Club" bobs up and down, and
// nothing else in the card moves.

const progress: ClubProgress = {
  today: "2026-11-25",
  goal: { type: "daily", target: 1, effectiveFrom: "2026-11-15" },
  periodEnd: "2026-11-25",
  daysLeft: 0,
  memberCount: 1,
  reachedCount: 0,
  checkedIn: [],
  notCheckedIn: [{ id: "u1", displayName: "มายด์", avatarUrl: null, isMe: true }],
  members: [],
  longestStreak: null,
};

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restore?.();
  restore = undefined;
  Object.defineProperty(document, "visibilityState", { value: "visible", configurable: true });
});

const emojiEl = () => screen.getByText("🏃");

function bobbing(el: HTMLElement): boolean {
  return el.className.includes("animate-bob") || el.querySelector(".animate-bob") !== null;
}

describe("club emoji bob in the today card (task 070)", () => {
  it("bobs the emoji, hidden from screen readers, when motion is allowed", () => {
    render(<TodayCard clubId="c" emoji="🏃" progress={progress} />);
    const el = emojiEl();
    expect(el.className).toContain("animate-bob");
    expect(el.closest("[aria-hidden='true']")).not.toBeNull();
  });

  it("moves nothing else in the card", () => {
    const { container } = render(<TodayCard clubId="c" emoji="🏃" progress={progress} />);
    const moving = [...container.querySelectorAll<HTMLElement>("[class*='animate-']")];
    expect(moving).toEqual([emojiEl()]);
    expect(screen.getByTestId("today-checked-in-count").className).not.toContain("animate-");
  });

  it("bobs on the equal-height desktop card too", () => {
    render(<TodayCard clubId="c" emoji="🏃" progress={progress} fill />);
    expect(emojiEl().className).toContain("animate-bob");
  });

  it("does not bob with reduced motion", () => {
    restore = mockReducedMotion(true);
    const { container } = render(<TodayCard clubId="c" emoji="🏃" progress={progress} />);
    expect(emojiEl()).toBeTruthy();
    expect(bobbing(container)).toBe(false);
  });

  it("shows nothing for a club without an emoji", () => {
    const { container } = render(<TodayCard clubId="c" progress={progress} />);
    expect(container.querySelector(".animate-bob")).toBeNull();
    expect(container.querySelector("[aria-hidden='true'].text-\\[56px\\]")).toBeNull();
  });

  it("pauses while the tab is hidden and runs again when it is back", () => {
    render(<TodayCard clubId="c" emoji="🏃" progress={progress} />);
    // The pause rule reaches descendants of the marked element, so the mark sits above the bobbing box.
    const paused = () => emojiEl().closest("[data-motion-paused='true']") !== null;
    expect(paused()).toBe(false);
    act(() => {
      Object.defineProperty(document, "visibilityState", { value: "hidden", configurable: true });
      document.dispatchEvent(new Event("visibilitychange"));
    });
    expect(paused()).toBe(true);
    act(() => {
      Object.defineProperty(document, "visibilityState", { value: "visible", configurable: true });
      document.dispatchEvent(new Event("visibilitychange"));
    });
    expect(paused()).toBe(false);
  });
});
