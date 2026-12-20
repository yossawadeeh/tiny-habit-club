// @vitest-environment jsdom
import { afterEach, describe, expect, it } from "vitest";
import { inertOutside } from "./modal";

function child(attr?: string): HTMLElement {
  const el = document.createElement("div");
  if (attr) el.setAttribute(attr, "");
  document.body.append(el);
  return el;
}

afterEach(() => {
  document.body.replaceChildren();
});

describe("inertOutside (task 055, task 065)", () => {
  it("makes the rest of the body inert except the layer and the toasts, and undoes only its own", () => {
    const page = child();
    const toasts = child("data-toast-region");
    const before = child("inert");
    const layer = child();
    const undo = inertOutside(layer);
    expect(page.hasAttribute("inert")).toBe(true);
    expect(toasts.hasAttribute("inert")).toBe(false);
    expect(layer.hasAttribute("inert")).toBe(false);
    undo();
    expect(page.hasAttribute("inert")).toBe(false);
    expect(before.hasAttribute("inert")).toBe(true);
  });

  it("puts an open dialog under a new one to sleep, unless asked to spare it", () => {
    const dialog = child("data-modal-layer");
    const layer = child();
    const undo = inertOutside(layer);
    expect(dialog.hasAttribute("inert")).toBe(true);
    undo();
    inertOutside(layer, { spareModals: true });
    expect(dialog.hasAttribute("inert")).toBe(false);
  });
});
