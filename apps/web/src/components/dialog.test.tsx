// @vitest-environment jsdom
import { useEffect } from "react";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import { Dialog } from "./dialog";
import { ToastProvider, useToast } from "./toast";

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

/* eslint-disable @typescript-eslint/no-non-null-assertion -- test helpers assert presence right before */
describe("Dialog focus trap and inert background (task 055)", () => {
  const tab = (shiftKey = false) => fireEvent.keyDown(window, { key: "Tab", shiftKey });

  it("wraps Tab from the last control to the first, and Shift+Tab back", () => {
    render(
      <Dialog title="บัญชี" onClose={() => undefined}>
        <button type="button">หนึ่ง</button>
        <button type="button">สอง</button>
      </Dialog>,
    );
    const close = screen.getByRole("button", { name: "ปิด" });
    const one = screen.getByRole("button", { name: "หนึ่ง" });
    const two = screen.getByRole("button", { name: "สอง" });
    two.focus();
    tab();
    expect(document.activeElement).toBe(close);
    close.focus();
    tab(true);
    expect(document.activeElement).toBe(two);
    one.focus();
    tab();
    expect(document.activeElement).toBe(one); // middle: left to the browser
  });

  it("pulls focus back in when it is outside the dialog", () => {
    render(
      <>
        <button type="button">หลังฉาก</button>
        <Dialog title="บัญชี" onClose={() => undefined}>
          <button type="button">ตกลง</button>
        </Dialog>
      </>,
    );
    screen.getByRole("button", { name: "หลังฉาก" }).focus();
    tab();
    expect(panel().contains(document.activeElement)).toBe(true);
  });

  it("makes the page behind inert while open, but not the dialog or the toast region", () => {
    const app = document.createElement("div");
    document.body.append(app);
    const toast = document.createElement("div");
    toast.setAttribute("data-toast-region", "");
    document.body.append(toast);
    const { unmount } = render(
      <Dialog title="บัญชี" onClose={() => undefined}>
        เนื้อหา
      </Dialog>,
    );
    expect(app.hasAttribute("inert")).toBe(true);
    expect(toast.hasAttribute("inert")).toBe(false);
    expect(backdrop()?.hasAttribute("inert")).toBe(false);
    unmount();
    expect(app.hasAttribute("inert")).toBe(false);
    app.remove();
    toast.remove();
  });

  it("returns focus to the opener when closed", () => {
    const opener = document.createElement("button");
    document.body.append(opener);
    opener.focus();
    const { unmount } = render(
      <Dialog title="บัญชี" onClose={() => undefined}>
        <button type="button">ตกลง</button>
      </Dialog>,
    );
    expect(document.activeElement).not.toBe(opener);
    unmount();
    expect(document.activeElement).toBe(opener);
    opener.remove();
  });

  it("still closes with Escape and a backdrop click", () => {
    const onClose = vi.fn();
    render(
      <Dialog title="บัญชี" onClose={onClose} closeOnBackdrop>
        เนื้อหา
      </Dialog>,
    );
    fireEvent.keyDown(window, { key: "Escape" });
    expect(onClose).toHaveBeenCalledTimes(1);
    fireEvent.click(backdrop()!);
    expect(onClose).toHaveBeenCalledTimes(2);
  });

  it("shows a toast above the dialog", () => {
    function Probe() {
      const { show } = useToast();
      useEffect(() => {
        show("บันทึกแล้ว");
      }, [show]);
      return null;
    }
    render(
      <ToastProvider>
        <Probe />
        <Dialog title="บัญชี" onClose={() => undefined}>
          เนื้อหา
        </Dialog>
      </ToastProvider>,
    );
    const region = screen.getByRole("status").parentElement!;
    const z = (el: Element | null | undefined) =>
      Number(/z-\[?(\d+)/.exec(el?.className ?? "")?.[1]);
    expect(z(region)).toBeGreaterThan(z(backdrop()));
    expect(region.hasAttribute("data-toast-region")).toBe(true);
  });
});

describe("Dialog icon and hideClose (task 068)", () => {
  it("shows a decorative emoji above the title and can leave out the ✕", () => {
    render(
      <Dialog title="ออกจากระบบไหม?" icon="👋" hideClose onClose={() => undefined}>
        <button type="button">ยกเลิก</button>
      </Dialog>,
    );
    expect(screen.queryByRole("button", { name: "ปิด" })).toBeNull();
    expect(panel().textContent).toContain("👋");
    // the emoji is not part of the accessible name
    expect(screen.getByRole("dialog", { name: "ออกจากระบบไหม?" })).toBeTruthy();
    // focus still lands on the first button inside
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "ยกเลิก" }));
  });

  it("keeps the ✕ by default", () => {
    render(
      <Dialog title="บัญชี" onClose={() => undefined}>
        เนื้อหา
      </Dialog>,
    );
    expect(screen.getByRole("button", { name: "ปิด" })).toBeTruthy();
  });
});
