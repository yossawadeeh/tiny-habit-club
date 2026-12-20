// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { mockIntersectionObserver, mockReducedMotion } from "@/test-utils";
import { useEnter } from "./use-enter";

function Box({ delay, enabled }: { delay?: number; enabled?: boolean }) {
  const enter = useEnter(delay, enabled);
  return (
    <div className={enter.className} style={enter.style} data-testid="box">
      hello
    </div>
  );
}

let restoreMotion: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restoreMotion?.();
  restoreMotion = undefined;
});

describe("useEnter (login, register, home: PRD 7.1 M14)", () => {
  it("plays the entrance once with the delay it is given, and never hides what is waiting", () => {
    render(<Box delay={160} />);
    const el = screen.getByTestId("box");
    expect(el.className).toContain("animate-enter");
    expect(el.className).not.toContain("opacity-0");
    expect(el.style.animationDelay).toBe("160ms");
  });

  it("sets no delay when there is none", () => {
    render(<Box />);
    expect(screen.getByTestId("box").style.animationDelay).toBe("");
  });

  it("does nothing when it is switched off", () => {
    render(<Box delay={80} enabled={false} />);
    const el = screen.getByTestId("box");
    expect(el.className).toBe("");
    expect(el.getAttribute("style")).toBeNull();
  });

  it("adds no class and no style under reduced motion", () => {
    restoreMotion = mockReducedMotion(true);
    render(<Box delay={160} />);
    const el = screen.getByTestId("box");
    expect(el.className).toBe("");
    expect(el.getAttribute("style")).toBeNull();
  });

  it("never creates an IntersectionObserver", () => {
    const io = mockIntersectionObserver();
    render(<Box delay={0} />);
    expect(io.created()).toBe(0);
    io.restore();
  });
});
