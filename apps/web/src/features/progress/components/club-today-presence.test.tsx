// @vitest-environment jsdom
import { act, cleanup, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useClubPresenceSync } from "@/hooks/use-club-presence";
import { useClubSocket } from "@/hooks/use-club-socket";
import { renderWithProviders } from "@/test-utils";
import type { PeriodProgress } from "@/types/progress";
import * as progressApi from "../api/progress-api";
import type { ClubProgress, MemberSummary } from "../api/progress-api";
import { ClubToday } from "./club-today";

vi.mock("../api/progress-api");

/** The club's WebSocket, driven by the test as the server. */
class FakeSocket {
  static all: FakeSocket[] = [];
  onopen: (() => void) | null = null;
  onmessage: ((e: { data: string }) => void) | null = null;
  onclose: ((e: { code: number }) => void) | null = null;
  onerror: (() => void) | null = null;
  constructor(readonly url: string) {
    FakeSocket.all.push(this);
  }
  sent: string[] = [];
  closed = false;
  send(data: string) {
    this.sent.push(data);
  }
  close() {
    this.closed = true;
  }
  open() {
    act(() => {
      this.onopen?.();
    });
  }
  say(type: string, payload: unknown) {
    act(() => {
      this.onmessage?.({ data: JSON.stringify({ type, payload }) });
    });
  }
}
const socket = () => {
  const s = FakeSocket.all.at(-1);
  if (!s) throw new Error("no socket");
  return s;
};

const member = (id: string, displayName: string, isMe = false): MemberSummary => ({
  id,
  displayName,
  avatarUrl: null,
  isMe,
});
const mind = member("u1", "มายด์", true);
const ton = member("u2", "ต้น");
const fan = member("u3", "แฟน");
const june = member("u4", "จูน");
const beam = member("u5", "บีม");

const prog = (count: number): PeriodProgress => ({
  goalType: "weekly",
  count,
  target: 3,
  missing: Math.max(0, 3 - count),
  daysLeft: 4,
  reached: count >= 3,
  badge: "",
  checkedInToday: false,
  streak: { current: 2, longest: 4, goalType: "weekly" },
});

const progress: ClubProgress = {
  today: "2026-11-25",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-15" },
  periodEnd: "2026-11-28",
  daysLeft: 4,
  memberCount: 5,
  reachedCount: 0,
  checkedIn: [
    {
      member: ton,
      checkIn: {
        id: "c1",
        date: "2026-11-25",
        message: null,
        isBackdated: false,
        hasPhoto: false,
        editedAt: null,
        createdAt: "2026-11-24T23:31:00Z",
      },
      overGoal: false,
    },
  ],
  notCheckedIn: [beam, june, fan, mind],
  members: [june, mind, ton, fan, beam].map((m) => ({ member: m, progress: prog(1) })),
  longestStreak: null,
};

function Page() {
  useClubSocket("c");
  useClubPresenceSync("c");
  return <ClubToday clubId="c" />;
}

function card(name: string) {
  const section = screen.getByRole("heading", { level: 2, name }).closest("section");
  if (!section) throw new Error("section not found");
  return section;
}

/** The goal box row of a member, by name. */
function row(name: string) {
  const box = card("🎯 เป้าสัปดาห์นี้");
  const li = within(box)
    .getAllByRole("listitem")
    .find((el) => el.textContent.includes(name));
  if (!li) throw new Error(`no row for ${name}`);
  return li;
}

beforeEach(() => {
  FakeSocket.all = [];
  vi.stubGlobal("WebSocket", FakeSocket);
  vi.stubGlobal(
    "fetch",
    vi.fn(() => Promise.resolve(new Response(null, { status: 426 }))),
  );
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(new Date("2026-11-25T20:00:00+07:00"));
  vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
});

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

describe("presence in the club page (task 042, US-11.1)", () => {
  it("shows green dots, the online count and last seen once the snapshot arrives", async () => {
    renderWithProviders(<Page />);
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    socket().open();
    expect(screen.queryByTestId("online-count")).toBeNull(); // not known yet

    socket().say("presence.snapshot", {
      members: [
        { memberId: "u1", online: true, lastSeenAt: null },
        { memberId: "u2", online: true, lastSeenAt: null },
        { memberId: "u3", online: false, lastSeenAt: "2026-11-25T19:45:00+07:00" },
        { memberId: "u4", online: false, lastSeenAt: "2026-11-25T18:00:00+07:00" },
        { memberId: "u5", online: false, lastSeenAt: "2026-11-10T09:00:00+07:00" },
        { memberId: "gone", online: true, lastSeenAt: null }, // not in the list: not counted
      ],
    });
    const today = card("☀️ วันนี้ของ Club");
    expect(screen.getByTestId("online-count").textContent).toBe("🟢 ออนไลน์ 2 คน");
    expect(within(today).getByRole("img", { name: "ต้น (ออนไลน์)" })).toBeTruthy();
    expect(within(today).getByRole("img", { name: "มายด์ (ออนไลน์)" })).toBeTruthy();
    expect(within(today).getByRole("img", { name: "แฟน" })).toBeTruthy();

    expect(row("ต้น").textContent).not.toContain("ออนไลน์"); // no text after the name; the avatar dot says it
    expect(within(row("ต้น")).getByRole("img", { name: "ต้น (ออนไลน์)" })).toBeTruthy();
    expect(row("แฟน").textContent).toContain("ออนไลน์ล่าสุด 15 นาทีที่แล้ว");
    expect(row("จูน").textContent).toContain("ออนไลน์ล่าสุด 2 ชั่วโมงที่แล้ว");
    expect(row("บีม").textContent).toContain("ออนไลน์ล่าสุด อ. 10 พ.ย. 2569"); // > 7 days (AC5)
  });

  it("follows members coming and going, and drops one who left (RT-W9)", async () => {
    renderWithProviders(<Page />);
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    socket().open();
    socket().say("presence.snapshot", {
      members: [
        { memberId: "u1", online: true, lastSeenAt: null },
        { memberId: "u3", online: false, lastSeenAt: null },
      ],
    });
    expect(screen.getByTestId("online-count").textContent).toBe("🟢 ออนไลน์ 1 คน");
    expect(row("แฟน").textContent).not.toContain("ออนไลน์"); // never seen: nothing

    socket().say("presence.online", { memberId: "u3" });
    expect(screen.getByTestId("online-count").textContent).toBe("🟢 ออนไลน์ 2 คน");
    expect(row("แฟน").textContent).not.toContain("ออนไลน์"); // online: dot only

    socket().say("presence.offline", { memberId: "u3", lastSeenAt: "2026-11-25T19:59:40+07:00" });
    expect(screen.getByTestId("online-count").textContent).toBe("🟢 ออนไลน์ 1 คน");
    expect(row("แฟน").textContent).toContain("ออนไลน์ล่าสุด เมื่อสักครู่");

    socket().say("presence.online", { memberId: "u2" });
    socket().say("presence.offline", { memberId: "u2", lastSeenAt: null });
    expect(screen.getByTestId("online-count").textContent).toBe("🟢 ออนไลน์ 1 คน");
    expect(row("ต้น").textContent).not.toContain("ออนไลน์");
  });
});
