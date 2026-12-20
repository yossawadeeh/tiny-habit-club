// @vitest-environment jsdom
import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import {
  mockIntersectionObserver,
  mockReducedMotion,
  type IntersectionObserverMock,
} from "@/test-utils";
import { useReveal } from "./use-reveal";

function Card({ delay }: { delay?: number }) {
  const reveal = useReveal<HTMLLIElement>(delay);
  return (
    <li ref={reveal.ref} className={reveal.className} style={reveal.style} data-testid="card">
      hello
    </li>
  );
}

let io: IntersectionObserverMock | undefined;
let restoreMotion: (() => void) | undefined;
afterEach(() => {
  cleanup();
  io?.restore();
  io = undefined;
  restoreMotion?.();
  restoreMotion = undefined;
});

describe("useReveal (landing, PRD 7.1 M10)", () => {
  it("hides the element until it scrolls into view, then plays the reveal once", () => {
    io = mockIntersectionObserver();
    render(<Card delay={180} />);
    const el = screen.getByTestId("card");
    expect(el.className).toContain("opacity-0");
    expect(el.className).not.toContain("animate-reveal");

    act(() => {
      io?.trigger(el, true);
    });
    expect(el.className).toContain("animate-reveal");
    expect(el.className).not.toContain("opacity-0");
    expect(el.style.animationDelay).toBe("180ms");

    // Leaving and re-entering view does not play it again (the observer is gone).
    act(() => {
      io?.trigger(el, false);
      io?.trigger(el, true);
    });
    expect(el.className).toContain("animate-reveal");
    expect(io.live()).toBe(0);
  });

  it("shows the element at once, with no class, under reduced motion", () => {
    restoreMotion = mockReducedMotion(true);
    io = mockIntersectionObserver();
    render(<Card delay={180} />);
    const el = screen.getByTestId("card");
    expect(el.className).toBe("");
    expect(el.getAttribute("style")).toBeNull();
    expect(io.created()).toBe(0);
  });

  it("never hides the element where there is no IntersectionObserver", () => {
    render(<Card />);
    expect(screen.getByTestId("card").className).not.toContain("opacity-0");
  });
});
