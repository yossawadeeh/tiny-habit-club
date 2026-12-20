// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import { TodayGreeting } from "./today-greeting";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("TodayGreeting", () => {
  it("greets with the server's date, not the device clock", () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-11-28T12:00:00+07:00")); // the device thinks it's Saturday
    render(<TodayGreeting today="2026-11-25" name="มายด์" />);
    expect(screen.getByText("พ. 25 พ.ย. 2569")).toBeTruthy();
    expect(screen.getByRole("heading", { name: "สวัสดีวันพุธ มายด์ 👋" })).toBeTruthy();
  });

  it("greets without a weekday until the server's date arrives", () => {
    render(<TodayGreeting today={undefined} name="มายด์" />);
    expect(screen.getByRole("heading", { name: "สวัสดี มายด์ 👋" })).toBeTruthy();
  });
});

describe("TodayGreeting decoration (task 064, PRD 7.1 M15)", () => {
  it("has a flower and a leaf beside the heading, hidden from screen readers", () => {
    const { container } = render(<TodayGreeting today="2026-11-25" name="มายด์" />);
    const decor = [...container.querySelectorAll<HTMLElement>("[data-decor]")];
    expect(decor.length).toBeGreaterThanOrEqual(2);
    for (const el of decor) {
      expect(el.closest('[aria-hidden="true"]')).not.toBeNull();
      expect(el.className).toContain("pointer-events-none");
    }
    // The heading still reads as before: the decoration is not part of it.
    expect(screen.getByRole("heading", { name: "สวัสดีวันพุธ มายด์ 👋" })).toBeTruthy();
    expect(container.querySelector("h1 [data-decor]")).toBeNull();
  });

  it("is still there but not moving under reduced motion", () => {
    const restore = mockReducedMotion(true);
    const { container } = render(<TodayGreeting today="2026-11-25" name="มายด์" />);
    restore();
    expect(container.querySelectorAll("[data-decor]").length).toBeGreaterThanOrEqual(2);
    expect(container.querySelectorAll('[class*="animate-"]')).toHaveLength(0);
  });
});
