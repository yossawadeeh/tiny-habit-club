// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import type { ReactionGroup } from "../api/activity-api";
import { ReactionBar } from "./reaction-bar";

// M5 (PRD 7.1): a reaction's emoji pops and its number counts up.

const ton = { id: "u2", displayName: "ต้น", isMe: false };
const fan = { id: "u3", displayName: "แฟน", isMe: false };
const fire = (...m: (typeof ton)[]): ReactionGroup => ({
  emoji: "🔥",
  count: m.length,
  members: m,
});
const heart = (...m: (typeof ton)[]): ReactionGroup => ({
  emoji: "❤️",
  count: m.length,
  members: m,
});

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restore?.();
  restore = undefined;
});

const ui = (reactions: ReactionGroup[]) => (
  <ReactionBar reactions={reactions} myReaction={null} onReact={() => undefined} />
);
const chip = (emoji: string) => {
  const el = document.querySelector<HTMLElement>(`[data-reaction-chip="${emoji}"]`);
  if (!el) throw new Error("chip not found");
  return el;
};

describe("ReactionBar motion (PRD 7.1 M5)", () => {
  it("plays nothing for the reactions there when it opens", () => {
    render(ui([fire(ton)]));
    expect(document.querySelector(".animate-pop, .animate-bump")).toBeNull();
  });

  it("scales the emoji and bumps the number when the count goes up", () => {
    const { rerender } = render(ui([fire(ton)]));
    rerender(ui([fire(ton, fan)]));
    expect(chip("🔥").querySelector(".animate-pop")?.textContent).toBe("🔥");
    expect(chip("🔥").querySelector(".animate-bump")?.textContent).toBe("2");
    expect(chip("🔥").querySelector("button")?.textContent).toBe("🔥 2");
  });

  it("stays quiet when the count goes down", () => {
    const { rerender } = render(ui([fire(ton, fan)]));
    rerender(ui([fire(ton)]));
    expect(document.querySelector(".animate-pop, .animate-bump")).toBeNull();
  });

  it("pops a chip for an emoji nobody had given, not the ones that were there", () => {
    const { rerender } = render(ui([fire(ton)]));
    rerender(ui([fire(ton), heart(fan)]));
    expect(chip("❤️").className).toContain("animate-pop");
    expect(chip("🔥").className).not.toContain("animate-pop");
  });

  it("only changes the values under reduced motion", () => {
    restore = mockReducedMotion(true);
    const { rerender } = render(ui([fire(ton)]));
    rerender(ui([fire(ton, fan), heart(fan)]));
    expect(chip("🔥").querySelector("button")?.textContent).toBe("🔥 2");
    expect(document.querySelector(".animate-pop, .animate-bump")).toBeNull();
  });

  it("fades the picker in (a fade only under reduced motion) without taking focus away", async () => {
    render(ui([]));
    await userEvent.click(screen.getByRole("button", { name: "เพิ่ม Reaction" }));
    const menu = screen.getByRole("menu", { name: "เลือก Reaction" });
    expect(menu.className).toContain("animate-menu-in");
    expect(menu.className).toContain("motion-reduce:animate-fade");
    expect(menu.contains(document.activeElement)).toBe(true);
  });
});
