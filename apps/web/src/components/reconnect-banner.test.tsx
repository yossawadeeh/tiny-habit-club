// @vitest-environment jsdom
import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ReconnectBanner } from "./reconnect-banner";

const RECONNECTING = "📡 กำลังเชื่อมต่อใหม่… ข้อมูลอาจไม่ล่าสุด";
const RECONNECTED = "✅ เชื่อมต่อแล้ว";

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("reconnect banner (US-9.1 AC6)", () => {
  it("stays hidden for a drop shorter than 2 seconds", () => {
    const { rerender } = render(<ReconnectBanner status="open" />);
    rerender(<ReconnectBanner status="reconnecting" />);
    act(() => {
      vi.advanceTimersByTime(1999);
    });
    rerender(<ReconnectBanner status="open" />);
    act(() => {
      vi.advanceTimersByTime(5000);
    });
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("shows after 2 seconds disconnected, then says connected for 2 seconds and goes away", () => {
    const { rerender } = render(<ReconnectBanner status="open" />);
    rerender(<ReconnectBanner status="reconnecting" />);
    act(() => {
      vi.advanceTimersByTime(2000);
    });
    expect(screen.getByRole("status").textContent).toBe(RECONNECTING);
    rerender(<ReconnectBanner status="open" />);
    expect(screen.getByRole("status").textContent).toBe(RECONNECTED);
    act(() => {
      vi.advanceTimersByTime(2000);
    });
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("shows when the first connection takes more than 2 seconds", () => {
    render(<ReconnectBanner status="connecting" />);
    act(() => {
      vi.advanceTimersByTime(2000);
    });
    expect(screen.getByRole("status").textContent).toBe(RECONNECTING);
  });

  it("hides once the stream has ended for good", () => {
    const { rerender } = render(<ReconnectBanner status="reconnecting" />);
    act(() => {
      vi.advanceTimersByTime(2000);
    });
    rerender(<ReconnectBanner status="ended" />);
    expect(screen.queryByRole("status")).toBeNull();
  });
});
