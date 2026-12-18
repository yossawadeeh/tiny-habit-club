// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import { Dialog } from "./dialog";

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restore?.();
  restore = undefined;
});

const panel = () => screen.getByRole("dialog");
const backdrop = () => panel().parentElement;

describe("Dialog motion (PRD 7.1 M7)", () => {
  it("fades the backdrop in; the panel slides up as a sheet and scales in when centred", () => {
    render(
      <Dialog title="บัญชี" onClose={() => undefined}>
        เนื้อหา
      </Dialog>,
    );
    expect(backdrop()?.className).toContain("animate-fade");
    expect(panel().className).toContain("animate-sheet-in");
    expect(panel().className).toContain("md:animate-dialog-in");
  });

  it("only fades under reduced motion", () => {
    restore = mockReducedMotion(true);
    render(
      <Dialog title="บัญชี" onClose={() => undefined}>
        เนื้อหา
      </Dialog>,
    );
    expect(panel().className).toContain("animate-fade");
    expect(panel().className).not.toContain("animate-sheet-in");
    expect(panel().className).not.toContain("animate-dialog-in");
  });

  it("still moves focus into the dialog (the animation takes none)", () => {
    render(
      <Dialog title="บัญชี" onClose={() => undefined}>
        <button type="button">ตกลง</button>
      </Dialog>,
    );
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "ตกลง" }));
  });
});
