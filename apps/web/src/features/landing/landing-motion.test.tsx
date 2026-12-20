// @vitest-environment jsdom
import { act, cleanup, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  mockIntersectionObserver,
  mockReducedMotion,
  renderWithProviders,
  type IntersectionObserverMock,
} from "@/test-utils";
import { LandingFeatures, LandingFinalCta, LandingHero, LandingSteps } from "./index";

// Landing animation (task 060, PRD 7.1 M8-M12, [C #59]).

function Landing() {
  return (
    <main>
      <LandingHero />
      <LandingFeatures />
      <LandingSteps />
      <LandingFinalCta />
    </main>
  );
}

const ANIMATED = '[class*="animate-"]';
const HIDDEN = ".opacity-0";

let io: IntersectionObserverMock | undefined;
let restoreMotion: (() => void) | undefined;
afterEach(() => {
  cleanup();
  vi.useRealTimers();
  io?.restore();
  io = undefined;
  restoreMotion?.();
  restoreMotion = undefined;
});

function previewOf(container: HTMLElement): HTMLElement {
  const preview = container.querySelector<HTMLElement>('[data-preview="app"]');
  if (!preview) throw new Error("no app preview");
  return preview;
}

/** Everything the page animates in a loop (the decorations) or plays once (reveals, entrances). */
function animated(container: HTMLElement): HTMLElement[] {
  return [...container.querySelectorAll<HTMLElement>(ANIMATED)];
}

describe("landing animation", () => {
  it("has flowers that rotate and float, and every decoration is hidden from screen readers", () => {
    const { container } = renderWithProviders(<Landing />);
    const looping = animated(container).filter((el) =>
      /animate-(bloom|sway|twinkle|flicker|float)\b/.test(el.className),
    );
    expect(looping.length).toBeGreaterThanOrEqual(6);
    expect(looping.some((el) => el.className.includes("animate-bloom"))).toBe(true);
    for (const el of looping) {
      expect(el.closest('[aria-hidden="true"]'), el.outerHTML).not.toBeNull();
      expect(el.className).toContain("pointer-events-none");
    }
  });

  it("keeps all the text of the page", () => {
    renderWithProviders(<Landing />);
    expect(screen.getByRole("heading", { level: 1 }).textContent).toContain("มีคนเห็น");
    expect(screen.getByRole("heading", { name: "ตั้งเป้าแบบชีวิตจริง" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "คุยกันใน Club" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: /เริ่มได้ใน/ })).toBeTruthy();
    expect(screen.getByText("ส่งลิงก์ชวนเพื่อน")).toBeTruthy();
    expect(screen.getByRole("link", { name: "เริ่มสร้าง Club" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "สร้าง Club แรก" })).toBeTruthy();
  });

  it("puts a pulsing ring behind each orange button, hidden from screen readers", () => {
    const { container } = renderWithProviders(<Landing />);
    const rings = [...container.querySelectorAll<HTMLElement>(".animate-cta-ring")];
    expect(rings).toHaveLength(2);
    for (const ring of rings) expect(ring.getAttribute("aria-hidden")).toBe("true");
    // The ring is a sibling of the link, not inside it: the link's name and size stay as they were.
    expect(
      screen.getByRole("link", { name: "เริ่มสร้าง Club" }).querySelector(".animate-cta-ring"),
    ).toBeNull();
  });

  it("hides the feature cards, the steps and the last section until they scroll into view", () => {
    io = mockIntersectionObserver();
    const { container } = renderWithProviders(<Landing />);
    const cards = [...container.querySelectorAll<HTMLElement>("ul > li")];
    expect(cards).toHaveLength(4);
    for (const card of cards) expect(card.className).toContain("opacity-0");
    const steps = [...container.querySelectorAll<HTMLElement>("ol > li")];
    expect(steps).toHaveLength(3);
    for (const step of steps) expect(step.className).toContain("opacity-0");
    expect(
      container.querySelector("#landing-cta-title")?.closest("section")?.querySelector(HIDDEN),
    ).not.toBeNull();

    // Scrolling to the second card shows that one only, with a little stagger.
    act(() => {
      io?.trigger(cards[1], true);
    });
    expect(cards[1].className).toContain("animate-reveal");
    expect(cards[1].className).not.toContain("opacity-0");
    expect(cards[0].className).toContain("opacity-0");

    act(() => {
      for (const step of steps) io?.trigger(step, true);
    });
    const delays = steps.map((s) => parseInt(s.style.animationDelay || "0", 10));
    expect(delays[0]).toBeLessThan(delays[1]);
    expect(delays[1]).toBeLessThan(delays[2]);
    for (const s of steps) expect(s.className).toContain("animate-reveal");
  });

  it("never hides anything where the browser has no IntersectionObserver", () => {
    const { container } = renderWithProviders(<Landing />);
    expect(container.querySelectorAll(HIDDEN)).toHaveLength(0);
  });

  it("starts the preview cards off screen and brings them in when the preview is seen", () => {
    io = mockIntersectionObserver();
    const { container } = renderWithProviders(<Landing />);
    const preview = previewOf(container);
    expect(preview.getAttribute("aria-hidden")).toBe("true");
    expect(preview.querySelectorAll(".animate-card")).toHaveLength(0);
    expect(preview.querySelectorAll(HIDDEN).length).toBeGreaterThanOrEqual(4);

    act(() => {
      io?.trigger(preview, true);
    });
    expect(preview.querySelectorAll(".animate-card")).toHaveLength(4);
    expect(preview.querySelectorAll(HIDDEN)).toHaveLength(0);
  });

  it("counts the preview card up to 2/3 the first time it is seen", () => {
    vi.useFakeTimers();
    const { container } = renderWithProviders(<Landing />);
    const preview = previewOf(container);
    expect(preview.textContent).toContain("0/3");
    act(() => {
      vi.advanceTimersByTime(3000);
    });
    expect(preview.textContent).toContain("2/3");
    expect(preview.textContent).not.toContain("0/3");
  });
});

describe("landing animation with reduced motion", () => {
  it("has no animation class anywhere, so nothing rotates, floats, pulses or slides", () => {
    restoreMotion = mockReducedMotion(true);
    io = mockIntersectionObserver();
    const { container } = renderWithProviders(<Landing />);
    expect(animated(container).map((el) => el.outerHTML.slice(0, 80))).toEqual([]);
    // No inline animation timing left behind either.
    expect(container.querySelectorAll('[style*="animation"]')).toHaveLength(0);
  });

  it("shows every piece of content at once, with no observer waiting", () => {
    restoreMotion = mockReducedMotion(true);
    io = mockIntersectionObserver();
    const { container } = renderWithProviders(<Landing />);
    expect(container.querySelectorAll(HIDDEN)).toHaveLength(0);
    expect(io.created()).toBe(0);
    expect(container.querySelectorAll("ul > li")).toHaveLength(4);
  });

  it("shows the finished preview card (2/3) from the first frame", () => {
    restoreMotion = mockReducedMotion(true);
    const { container } = renderWithProviders(<Landing />);
    const preview = previewOf(container);
    expect(preview.textContent).toContain("2/3");
    expect(preview.textContent).not.toContain("0/3");
  });

  it("keeps the decorations in place (still aria-hidden), just still", () => {
    restoreMotion = mockReducedMotion(true);
    const { container } = renderWithProviders(<Landing />);
    const flowers = [...container.querySelectorAll<HTMLElement>('[aria-hidden="true"]')].filter(
      (el) => /[🌸🌼🌻]/u.test(el.textContent),
    );
    expect(flowers.length).toBeGreaterThanOrEqual(3);
  });
});
