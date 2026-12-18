// @vitest-environment jsdom
import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { TOAST_DURATION_MS, ToastProvider, useToast } from "@/components/toast";

function Trigger({ message, tone }: { message: string; tone?: "success" | "error" }) {
  const toast = useToast();
  return (
    <button
      type="button"
      onClick={() => {
        toast.show(message, tone);
      }}
    >
      show
    </button>
  );
}

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("Toast", () => {
  it("shows the message and hides it after about 3 seconds", () => {
    render(
      <ToastProvider>
        <Trigger message="คัดลอกลิงก์แล้ว" />
      </ToastProvider>,
    );
    act(() => {
      screen.getByRole("button", { name: "show" }).click();
    });
    expect(screen.getByRole("status").textContent).toBe("คัดลอกลิงก์แล้ว");

    act(() => {
      vi.advanceTimersByTime(TOAST_DURATION_MS);
    });
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("sits in a polite live region so a screen reader reads it without moving focus", () => {
    render(
      <ToastProvider>
        <Trigger message="บันทึกแล้ว" />
      </ToastProvider>,
    );
    act(() => {
      screen.getByRole("button", { name: "show" }).click();
    });
    expect(screen.getByRole("status").parentElement?.getAttribute("aria-live")).toBe("polite");
  });

  it("keeps each toast for its own 3 seconds when two follow each other", () => {
    render(
      <ToastProvider>
        <Trigger message="บันทึกแล้ว" />
      </ToastProvider>,
    );
    const show = () => {
      act(() => {
        screen.getByRole("button", { name: "show" }).click();
      });
    };
    show();
    act(() => {
      vi.advanceTimersByTime(TOAST_DURATION_MS - 1000);
    });
    show();
    expect(screen.getAllByRole("status")).toHaveLength(2);
    act(() => {
      vi.advanceTimersByTime(1000);
    });
    expect(screen.getAllByRole("status")).toHaveLength(1);
    act(() => {
      vi.advanceTimersByTime(TOAST_DURATION_MS);
    });
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("announces errors as alerts", () => {
    render(
      <ToastProvider>
        <Trigger message="บันทึกไม่สำเร็จ" tone="error" />
      </ToastProvider>,
    );
    act(() => {
      screen.getByRole("button", { name: "show" }).click();
    });
    expect(screen.getByRole("alert").textContent).toBe("บันทึกไม่สำเร็จ");
  });

  it("throws a clear error when used outside the provider", () => {
    vi.spyOn(console, "error").mockImplementation(() => undefined);
    expect(() => render(<Trigger message="x" />)).toThrow(
      "useToast must be used inside <ToastProvider>",
    );
  });
});
