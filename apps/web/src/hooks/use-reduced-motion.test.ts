// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import { useReducedMotion } from "./use-reduced-motion";

let restore: (() => void) | undefined;
afterEach(() => {
  restore?.();
  restore = undefined;
});

describe("useReducedMotion", () => {
  it("is false where the OS does not ask for less motion", () => {
    restore = mockReducedMotion(false);
    expect(renderHook(() => useReducedMotion()).result.current).toBe(false);
  });

  it("is true when the OS asks for less motion (PRD 7.1)", () => {
    restore = mockReducedMotion(true);
    expect(renderHook(() => useReducedMotion()).result.current).toBe(true);
  });
});
