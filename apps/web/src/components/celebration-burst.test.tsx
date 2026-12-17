// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import { BURST_MS, CelebrationBurst, RISE_MS } from "./celebration-burst";

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restore?.();
  restore = undefined;
});

describe("CelebrationBurst", () => {
  it("ends every piece within 1.2 seconds (PRD 7.1)", () => {
    render(<CelebrationBurst />);
    const pieces = [...screen.getByTestId("celebration-burst").children] as HTMLElement[];
    expect(pieces.length).toBeGreaterThan(0);
    const ends = pieces.map(
      (el) => parseFloat(el.style.animationDelay) + parseFloat(el.style.animationDuration),
    );
    expect(Math.max(...ends)).toBeLessThanOrEqual(1200);
    expect(BURST_MS).toBeLessThanOrEqual(1200);
    expect(RISE_MS).toBeLessThanOrEqual(BURST_MS);
  });

  it("is hidden from screen readers and absent under reduced motion", () => {
    render(<CelebrationBurst />);
    expect(screen.getByTestId("celebration-burst").getAttribute("aria-hidden")).toBe("true");
    cleanup();
    restore = mockReducedMotion(true);
    render(<CelebrationBurst />);
    expect(screen.queryByTestId("celebration-burst")).toBeNull();
  });
});
