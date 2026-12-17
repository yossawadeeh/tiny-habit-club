// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { useFreshKeys } from "./use-fresh-keys";

describe("useFreshKeys", () => {
  it("has nothing fresh on the first render, even with keys", () => {
    const { result } = renderHook(() => useFreshKeys(["a", "b"]));
    expect(result.current.size).toBe(0);
  });

  it("has nothing fresh while the keys are not loaded yet, and none for the first load", () => {
    const { result, rerender } = renderHook(({ keys }) => useFreshKeys(keys), {
      initialProps: { keys: undefined as string[] | undefined },
    });
    rerender({ keys: ["a", "b"] });
    expect(result.current.size).toBe(0);
  });

  it("marks keys that arrive later, and forgets them at the next change", () => {
    const { result, rerender } = renderHook(({ keys }) => useFreshKeys(keys), {
      initialProps: { keys: ["a"] },
    });
    rerender({ keys: ["a", "b"] });
    expect([...result.current]).toEqual(["b"]);
    rerender({ keys: ["a", "b"] });
    expect([...result.current]).toEqual(["b"]);
    rerender({ keys: ["a", "b", "c"] });
    expect([...result.current]).toEqual(["c"]);
  });

  it("leading: only new keys on top are fresh, not older ones appended", () => {
    const { result, rerender } = renderHook(({ keys }) => useFreshKeys(keys, { leading: true }), {
      initialProps: { keys: ["5", "4"] },
    });
    rerender({ keys: ["5", "4", "3", "2"] });
    expect(result.current.size).toBe(0);
    rerender({ keys: ["6", "5", "4", "3", "2"] });
    expect([...result.current]).toEqual(["6"]);
  });
});
