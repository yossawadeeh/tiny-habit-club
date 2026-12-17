// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import { Bump } from "./bump";

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restore?.();
  restore = undefined;
});

function renderBump(value: number) {
  const ui = (v: number) => (
    <span data-testid="n">
      <Bump value={v}>{v}</Bump>
    </span>
  );
  const r = render(ui(value));
  return (v: number) => {
    r.rerender(ui(v));
  };
}
const bumpEl = () => screen.getByTestId("n").firstElementChild as HTMLElement;

describe("Bump", () => {
  it("does not play when first shown", () => {
    renderBump(2);
    expect(bumpEl().className).not.toContain("animate-bump");
  });

  it("plays when the number goes up", () => {
    const set = renderBump(2);
    set(3);
    expect(bumpEl().className).toContain("animate-bump");
    expect(bumpEl().textContent).toBe("3");
  });

  it("does not play when the number goes down", () => {
    const set = renderBump(3);
    set(2);
    expect(bumpEl().className).not.toContain("animate-bump");
    expect(bumpEl().textContent).toBe("2");
  });

  it("shows the number without moving when the OS asks for less motion", () => {
    restore = mockReducedMotion(true);
    const set = renderBump(2);
    set(3);
    expect(bumpEl().className).not.toContain("animate-bump");
    expect(bumpEl().textContent).toBe("3");
  });
});
