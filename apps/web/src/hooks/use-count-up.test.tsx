// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import { useCountUp } from "./use-count-up";

let restore: (() => void) | undefined;
beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
  restore?.();
  restore = undefined;
});

describe("useCountUp (landing, PRD 7.1 M12)", () => {
  it("starts at 0 and counts up one step at a time after the delay", () => {
    const { result } = renderHook(() => useCountUp(2, { delayMs: 500, stepMs: 400 }));
    expect(result.current).toBe(0);
    act(() => {
      vi.advanceTimersByTime(499);
    });
    expect(result.current).toBe(0);
    act(() => {
      vi.advanceTimersByTime(1);
    });
    expect(result.current).toBe(1);
    act(() => {
      vi.advanceTimersByTime(400);
    });
    expect(result.current).toBe(2);
    act(() => {
      vi.advanceTimersByTime(5000);
    });
    expect(result.current).toBe(2);
  });

  it("does not start until enabled", () => {
    const { result, rerender } = renderHook(
      ({ on }) => useCountUp(2, { delayMs: 0, stepMs: 100, enabled: on }),
      { initialProps: { on: false } },
    );
    act(() => {
      vi.advanceTimersByTime(1000);
    });
    expect(result.current).toBe(0);
    rerender({ on: true });
    act(() => {
      vi.advanceTimersByTime(200);
    });
    expect(result.current).toBe(2);
  });

  it("is the final number at once under reduced motion", () => {
    restore = mockReducedMotion(true);
    const { result } = renderHook(() => useCountUp(2, { delayMs: 500, stepMs: 400 }));
    expect(result.current).toBe(2);
  });

  it("clears its timers when unmounted", () => {
    const { unmount } = renderHook(() => useCountUp(2, { delayMs: 500, stepMs: 400 }));
    unmount();
    expect(vi.getTimerCount()).toBe(0);
  });
});
