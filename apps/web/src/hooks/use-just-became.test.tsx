// @vitest-environment jsdom
import { cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import { useJustBecame } from "./use-just-became";

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restore?.();
  restore = undefined;
});

describe("useJustBecame", () => {
  it("is false when first shown, even when already true", () => {
    expect(renderHook(() => useJustBecame(true)).result.current).toBe(false);
    expect(renderHook(() => useJustBecame(false)).result.current).toBe(false);
  });

  it("is true after false turns true, and false again after it goes back", () => {
    const { result, rerender } = renderHook(({ v }) => useJustBecame(v), {
      initialProps: { v: false },
    });
    rerender({ v: true });
    expect(result.current).toBe(true);
    rerender({ v: false });
    expect(result.current).toBe(false);
  });

  it("stays false under reduced motion", () => {
    restore = mockReducedMotion(true);
    const { result, rerender } = renderHook(({ v }) => useJustBecame(v), {
      initialProps: { v: false },
    });
    rerender({ v: true });
    expect(result.current).toBe(false);
  });
});
