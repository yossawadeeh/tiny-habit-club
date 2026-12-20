// @vitest-environment jsdom
import { act, cleanup, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { HomePage } from "./home-page";

const { getMock } = vi.hoisted(() => ({ getMock: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get: getMock, post: vi.fn() } }));
vi.mock("@/hooks/use-server-today", () => ({ useServerToday: () => ({ data: "2026-11-25" }) }));

// Home animation (task 064, PRD 7.1 M15): a hidden tab pauses the loops, the layout is untouched.

function setVisibility(state: "visible" | "hidden") {
  Object.defineProperty(document, "visibilityState", { value: state, configurable: true });
  document.dispatchEvent(new Event("visibilitychange"));
}

beforeEach(() => {
  getMock.mockImplementation((url: string) =>
    Promise.resolve({
      data: {
        apiVersion: "1.0.0",
        data:
          url === "/clubs"
            ? { items: [] }
            : { item: { id: "u1", email: "mind@x.com", displayName: "มายด์", avatarUrl: null } },
      },
    }),
  );
});
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
  setVisibility("visible");
});

describe("HomePage motion", () => {
  it("pauses the loops while the tab is hidden, through a wrapper that adds no box", async () => {
    const { container } = renderWithProviders(<HomePage />);
    await screen.findByRole("heading", { name: "เริ่ม Habit แรกของคุณ" });
    const root = container.firstElementChild;
    expect(root?.className).toBe("contents");
    expect(root?.getAttribute("data-motion-paused")).toBeNull();
    act(() => {
      setVisibility("hidden");
    });
    expect(root?.getAttribute("data-motion-paused")).toBe("true");
    act(() => {
      setVisibility("visible");
    });
    expect(root?.getAttribute("data-motion-paused")).toBeNull();
  });

  it("keeps the greeting and the empty state's words", async () => {
    renderWithProviders(<HomePage />);
    expect(await screen.findByRole("heading", { name: "สวัสดีวันพุธ มายด์ 👋" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "สร้าง Club แรก" })).toBeTruthy();
  });
});
