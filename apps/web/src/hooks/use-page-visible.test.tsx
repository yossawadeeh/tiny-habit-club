// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { usePageVisible } from "./use-page-visible";

function setVisibility(state: "visible" | "hidden") {
  Object.defineProperty(document, "visibilityState", { value: state, configurable: true });
  document.dispatchEvent(new Event("visibilitychange"));
}

afterEach(() => {
  cleanup();
  setVisibility("visible");
});

describe("usePageVisible", () => {
  it("follows the tab being hidden and shown again", () => {
    const { result } = renderHook(() => usePageVisible());
    expect(result.current).toBe(true);
    act(() => {
      setVisibility("hidden");
    });
    expect(result.current).toBe(false);
    act(() => {
      setVisibility("visible");
    });
    expect(result.current).toBe(true);
  });
});
