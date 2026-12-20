// @vitest-environment jsdom
import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { mockIntersectionObserver, type IntersectionObserverMock } from "@/test-utils";
import { useInView } from "./use-in-view";

function Probe({ disabled = false }: { disabled?: boolean }) {
  const { ref, inView } = useInView<HTMLDivElement>({ disabled });
  return (
    <div ref={ref} data-testid="probe">
      {inView ? "in" : "out"}
    </div>
  );
}

let io: IntersectionObserverMock | undefined;
afterEach(() => {
  cleanup();
  io?.restore();
  io = undefined;
});

describe("useInView", () => {
  it("is in view at once where there is no IntersectionObserver (content is never hidden)", () => {
    render(<Probe />);
    expect(screen.getByTestId("probe").textContent).toBe("in");
  });

  it("is in view at once when the observer cannot be created", () => {
    Reflect.set(window, "IntersectionObserver", function Broken() {
      throw new Error("no");
    });
    try {
      render(<Probe />);
      expect(screen.getByTestId("probe").textContent).toBe("in");
    } finally {
      Reflect.deleteProperty(window, "IntersectionObserver");
    }
  });

  it("waits for the element to intersect, then stays in view and lets go of the observer", () => {
    io = mockIntersectionObserver();
    render(<Probe />);
    const el = screen.getByTestId("probe");
    expect(el.textContent).toBe("out");
    expect(io.live()).toBe(1);

    act(() => {
      io?.trigger(el, false);
    });
    expect(el.textContent).toBe("out");

    act(() => {
      io?.trigger(el, true);
    });
    expect(el.textContent).toBe("in");
    expect(io.live()).toBe(0);
  });

  it("does not observe at all when disabled, and is in view", () => {
    io = mockIntersectionObserver();
    render(<Probe disabled />);
    expect(screen.getByTestId("probe").textContent).toBe("in");
    expect(io.created()).toBe(0);
  });

  it("lets go of the observer when unmounted", () => {
    io = mockIntersectionObserver();
    const { unmount } = render(<Probe />);
    expect(io.live()).toBe(1);
    unmount();
    expect(io.live()).toBe(0);
  });
});
