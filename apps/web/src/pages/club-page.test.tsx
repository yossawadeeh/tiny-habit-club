// @vitest-environment jsdom
import { cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api } from "@/service/api";
import { renderWithProviders } from "@/test-utils";
import type { CheckIn } from "@/types/check-in";
import type { PeriodProgress } from "@/types/progress";
import { ClubPage } from "./club-page";

const me = { id: "u1", displayName: "มายด์", avatarUrl: null, isMe: true };
const progress: PeriodProgress = {
  goalType: "daily",
  count: 0,
  target: 1,
  missing: 1,
  daysLeft: 1,
  reached: false,
  badge: "at_risk",
  checkedInToday: false,
  streak: { current: 1, longest: 1, goalType: "daily" },
};
const yesterday: CheckIn = {
  id: "ci-24",
  date: "2026-11-24",
  message: null,
  isBackdated: false,
  hasPhoto: false,
  editedAt: null,
  createdAt: "2026-11-24T00:10:00Z",
};

const club = {
  id: "c",
  name: "อ่านหนังสือ",
  description: null,
  emoji: "📚",
  role: "owner",
  memberCount: 1,
  maxMembers: 30,
  startDate: "2026-11-24",
  goal: { type: "daily", target: 1, effectiveFrom: "2026-11-24" },
  pendingGoal: null,
  inviteToken: "t",
  today: "2026-11-25",
  myCheckIn: null,
};

const history = {
  member: me,
  today: "2026-11-25",
  month: "2026-11",
  firstMonth: "2026-11",
  lastMonth: "2026-11",
  days: Array.from({ length: 30 }, (_, i) => {
    const date = `2026-11-${String(i + 1).padStart(2, "0")}`;
    if (i < 23) return { date, state: "not_member", checkIn: null };
    if (i === 23) return { date, state: "checked_in", checkIn: yesterday };
    if (i === 24) return { date, state: "today", checkIn: null };
    return { date, state: "future", checkIn: null };
  }),
  periods: [],
  streak: { current: 1, longest: 1, goalType: "daily" },
};

/** The API at the HTTP boundary: one item per "METHOD /path". */
const responses: Record<string, unknown> = {
  "get /clubs/c": club,
  "get /clubs/c/check-ins/today": {
    today: "2026-11-25",
    checkIn: null,
    yesterday: { date: "2026-11-24", canBackdate: true, checkIn: yesterday },
  },
  "get /clubs/c/progress": {
    today: "2026-11-25",
    goal: club.goal,
    periodEnd: "2026-11-25",
    daysLeft: 1,
    memberCount: 1,
    reachedCount: 0,
    checkedIn: [],
    notCheckedIn: [me],
    members: [{ member: me, progress }],
    longestStreak: { member: me, longest: 1, goalType: "daily" },
  },
  "get /clubs/c/members/u1/history": history,
  "delete /clubs/c/check-ins/ci-24": null,
  "get /auth/me": { id: "u1", email: "mind@x.com", displayName: "มายด์", avatarUrl: null },
};

const original = api.defaults.adapter;
type Adapter = Extract<NonNullable<typeof original>, (...args: never[]) => unknown>;

/** Yesterday's check-in is gone once cancelled. */
const afterCancel = {
  ...history,
  days: history.days.map((d) =>
    d.date === "2026-11-24" ? { ...d, state: "missed", checkIn: null } : d,
  ),
};

/**
 * Answers from `responses` and records every request as "METHOD /path". After
 * the DELETE, my history comes back without yesterday's check-in.
 */
function fakeApi(): string[] {
  const calls: string[] = [];
  const table = { ...responses };
  const adapter: Adapter = (config) => {
    const key = `${config.method ?? "get"} ${config.url ?? ""}`;
    calls.push(key);
    if (!(key in table)) {
      return Promise.reject(new Error(`unexpected request ${key}`));
    }
    if (key.startsWith("delete ")) table["get /clubs/c/members/u1/history"] = afterCancel;
    return Promise.resolve({
      data: { data: { item: table[key] } },
      status: 200,
      statusText: "OK",
      headers: {},
      config,
    });
  };
  api.defaults.adapter = adapter;
  return calls;
}

/** The club's stream: one open connection the test writes server-sent events to. */
function fakeStream() {
  const encoder = new TextEncoder();
  const opened: ReadableStreamDefaultController<Uint8Array>[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(() => {
      const body = new ReadableStream<Uint8Array>({
        start(c) {
          opened.push(c);
        },
      });
      return Promise.resolve(new Response(body, { status: 200 }));
    }),
  );
  return {
    send: async (text: string) => {
      await waitFor(() => {
        expect(opened).toHaveLength(1);
      });
      opened[0]?.enqueue(encoder.encode(text));
    },
  };
}

beforeEach(() => {
  fakeStream();
});

afterEach(() => {
  cleanup();
  api.defaults.adapter = original;
  vi.unstubAllGlobals();
});

describe("club page: cancel yesterday from my calendar ([C #42], [C #52])", () => {
  it("asks to confirm, cancels and refreshes the calendar", async () => {
    const calls = fakeApi();
    const count = (key: string) => calls.filter((c) => c === key).length;
    renderWithProviders(
      <Routes>
        <Route path="/clubs/:clubId" element={<ClubPage />} />
      </Routes>,
      { path: "/clubs/c" },
    );
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "อ. 24 พ.ย. 2569 Check-in แล้ว" }));
    const popup = await screen.findByRole("dialog", { name: "อ. 24 พ.ย. 2569" });
    await user.click(within(popup).getByRole("button", { name: "ยกเลิก Check-in" }));

    const dialog = screen.getByRole("dialog", { name: "ยกเลิก Check-in ของเมื่อวานไหม?" });
    expect(count("delete /clubs/c/check-ins/ci-24")).toBe(0);
    const loads = count("get /clubs/c/members/u1/history");
    await user.click(within(dialog).getByRole("button", { name: "ยกเลิก Check-in" }));

    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
    expect(count("delete /clubs/c/check-ins/ci-24")).toBe(1);
    await waitFor(() => {
      expect(count("get /clubs/c/members/u1/history")).toBeGreaterThan(loads);
    });
    // The popup and confirm are gone: focus is back on yesterday's day, not the page body.
    const day = await screen.findByRole("button", { name: "อ. 24 พ.ย. 2569 ไม่ได้ทำ" });
    await waitFor(() => {
      expect(document.activeElement).toBe(day);
    });
  });
});

function renderClubPage() {
  renderWithProviders(
    <Routes>
      <Route path="/clubs/:clubId" element={<ClubPage />} />
    </Routes>,
    { path: "/clubs/c" },
  );
}

describe("club page: live updates (US-7.1 AC4, US-9.1 AC4)", () => {
  it("refetches the today card when a friend checks in, without reloading the club", async () => {
    const calls = fakeApi();
    const stream = fakeStream();
    const count = (key: string) => calls.filter((c) => c === key).length;
    renderClubPage();
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    await stream.send("id: 1\nevent: ready\ndata: {}\n\n");
    await waitFor(() => {
      expect(count("get /clubs/c/progress")).toBeGreaterThanOrEqual(2);
    });
    const progressLoads = count("get /clubs/c/progress");
    const clubLoads = count("get /clubs/c");

    await stream.send(
      'id: 2\nevent: checkin.created\ndata: {"memberId":"u2","checkInId":"x","date":"2026-11-25"}\n\n',
    );

    await waitFor(() => {
      expect(count("get /clubs/c/progress")).toBe(progressLoads + 1);
    });
    expect(count("get /clubs/c")).toBe(clubLoads);
  });

  it("also refetches my check-in when I checked in from another tab (E17)", async () => {
    const calls = fakeApi();
    const stream = fakeStream();
    const count = (key: string) => calls.filter((c) => c === key).length;
    renderClubPage();
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    await stream.send("id: 1\nevent: ready\ndata: {}\n\n");
    await waitFor(() => {
      expect(count("get /clubs/c")).toBeGreaterThanOrEqual(2);
    });
    const clubLoads = count("get /clubs/c");

    await stream.send(
      'id: 2\nevent: checkin.created\ndata: {"memberId":"u1","checkInId":"y","date":"2026-11-25"}\n\n',
    );

    await waitFor(() => {
      expect(count("get /clubs/c")).toBe(clubLoads + 1);
    });
  });

  it("reloads everything when the server says the missed events are too many (RT-S4)", async () => {
    const calls = fakeApi();
    const stream = fakeStream();
    const count = (key: string) => calls.filter((c) => c === key).length;
    renderClubPage();
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    await stream.send("id: 1\nevent: ready\ndata: {}\n\n");
    await waitFor(() => {
      expect(count("get /clubs/c/check-ins/today")).toBeGreaterThanOrEqual(2);
    });
    const dayLoads = count("get /clubs/c/check-ins/today");

    await stream.send("id: 150\nevent: reset\ndata: {}\n\n");

    await waitFor(() => {
      expect(count("get /clubs/c/check-ins/today")).toBe(dayLoads + 1);
    });
  });
});
