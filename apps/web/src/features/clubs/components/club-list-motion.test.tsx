// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  mockIntersectionObserver,
  mockReducedMotion,
  renderWithProviders,
  type IntersectionObserverMock,
} from "@/test-utils";
import type { PeriodProgress } from "@/types/progress";
import { ClubList } from "./club-list";
import * as clubsApi from "../api/clubs-api";
import type { Club } from "../api/clubs-api";

vi.mock("../api/clubs-api");

// Home animation (task 064, PRD 7.1 M14-M15, [C #64]): calm, once, never on the card's words.

const prog = (streak: number): PeriodProgress => ({
  goalType: "weekly",
  count: 1,
  target: 3,
  missing: 2,
  daysLeft: 4,
  reached: false,
  badge: "",
  checkedInToday: false,
  streak: { current: streak, longest: 7, goalType: "weekly" },
});

const club = (n: number, streak = 5): Club => ({
  id: `c${String(n)}`,
  name: `Club ${String(n)}`,
  description: null,
  emoji: "🏃",
  role: "member",
  memberCount: 5,
  maxMembers: 30,
  checkedInCount: 2,
  startDate: "2026-11-25",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-25" },
  pendingGoal: null,
  inviteToken: "tok",
  today: "2026-11-25",
  myCheckIn: null,
  myProgress: prog(streak),
});

let io: IntersectionObserverMock | undefined;
let restoreMotion: (() => void) | undefined;
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
  io?.restore();
  io = undefined;
  restoreMotion?.();
  restoreMotion = undefined;
});

async function cards(count: number, streak = 5): Promise<HTMLElement[]> {
  vi.mocked(clubsApi.listClubs).mockResolvedValue({
    clubs: Array.from({ length: count }, (_, i) => club(i + 1, streak)),
    maxClubs: 20,
  });
  renderWithProviders(<ClubList />);
  await screen.findByRole("heading", { name: /Club 1/ });
  return screen.getAllByRole("heading", { level: 2 }).map((h) => {
    const card = h.closest("section");
    if (!card) throw new Error("card not found");
    return card;
  });
}

const delay = (el: HTMLElement) => parseInt(el.style.animationDelay || "0", 10);

describe("Home club cards", () => {
  it("rise in one after another, each a little later, and stop waiting after the sixth", async () => {
    const list = await cards(8);
    expect(list).toHaveLength(8);
    for (const card of list) expect(card.className).toContain("animate-enter");
    for (let i = 1; i < 6; i++) expect(delay(list[i])).toBeGreaterThan(delay(list[i - 1]));
    expect(delay(list[6])).toBe(delay(list[5]));
    expect(delay(list[7])).toBe(delay(list[5]));
    expect(delay(list[5])).toBeLessThanOrEqual(600);
  });

  it("lift a little under the mouse and keep the one-column grid rule", async () => {
    const list = await cards(1);
    expect(list[0].className).toContain("hover-lift");
    expect(list[0].parentElement?.className).toContain("auto-fill");
  });

  it("move only the 🔥, never the words or numbers", async () => {
    const [card] = await cards(1);
    const flame = card.querySelector<HTMLElement>(".animate-flicker");
    expect(flame?.textContent).toBe("🔥");
    expect(flame?.getAttribute("aria-hidden")).toBe("true");
    expect(card.textContent).toContain("🔥 Streak 5 สัปดาห์");
    expect(card.textContent).toContain("1/3 ครั้ง");
    const moving = [...card.querySelectorAll('[class*="animate-"]')].filter(
      (el) => el !== flame && el !== card,
    );
    expect(moving).toHaveLength(0);
  });

  it("leave the 🔥 still while the streak is zero", async () => {
    const [card] = await cards(1, 0);
    expect(card.querySelector(".animate-flicker")).toBeNull();
    expect(card.textContent).toContain("🔥 Streak 0 สัปดาห์");
  });

  it("have no animation, no hover lift and no observer under reduced motion", async () => {
    restoreMotion = mockReducedMotion(true);
    io = mockIntersectionObserver();
    const list = await cards(3);
    for (const card of list) {
      expect(card.className).not.toMatch(/animate-/);
      expect(card.style.animationDelay).toBe("");
      expect(card.querySelector('[class*="animate-"]')).toBeNull();
    }
    expect(io.created()).toBe(0);
  });
});

describe("Home empty state", () => {
  it("has a swaying sprout and flowers, hidden from screen readers, and the same words", async () => {
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [], maxClubs: 20 });
    renderWithProviders(<ClubList />);
    const heading = await screen.findByRole("heading", { name: "เริ่ม Habit แรกของคุณ" });
    const box = heading.closest("section");
    const decor = [...(box?.querySelectorAll<HTMLElement>("[data-decor]") ?? [])];
    expect(decor.length).toBeGreaterThanOrEqual(3);
    for (const el of decor) {
      expect(el.closest('[aria-hidden="true"]')).not.toBeNull();
      expect(el.className).toContain("pointer-events-none");
    }
    expect(decor.some((el) => el.className.includes("animate-bloom"))).toBe(true);
    expect(screen.getByRole("link", { name: "สร้าง Club แรก" })).toBeTruthy();
    expect(box?.querySelector("a [data-decor]")).toBeNull();
  });

  it("has no animation under reduced motion", async () => {
    restoreMotion = mockReducedMotion(true);
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [], maxClubs: 20 });
    renderWithProviders(<ClubList />);
    const heading = await screen.findByRole("heading", { name: "เริ่ม Habit แรกของคุณ" });
    expect(heading.closest("section")?.querySelectorAll('[class*="animate-"]')).toHaveLength(0);
  });
});
