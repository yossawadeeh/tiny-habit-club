// @vitest-environment jsdom
import { cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Link, Route, Routes } from "react-router-dom";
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
  "get /clubs/c/activities": { items: [], nextBefore: null },
  "get /clubs/c/activities/7": {
    id: "7",
    type: "checkin",
    createdAt: "2026-11-25T06:58:00+07:00",
    actor: { id: "u2", displayName: "แฟน", avatarUrl: null, isMe: false, hasLeft: false },
    checkIn: { ...yesterday, id: "ci-7", date: "2026-11-25", message: "วิ่งแล้ว" },
    changedFields: [],
    goal: null,
    reactions: [],
    myReaction: null,
    reaction: null,
  },
  "get /clubs/c/activities/9": {
    id: "9",
    type: "club_updated",
    createdAt: "2026-11-25T07:00:00+07:00",
    actor: { id: "u1", displayName: "มายด์", avatarUrl: null, isMe: true, hasLeft: false },
    checkIn: null,
    changedFields: ["name", "emoji"],
    goal: null,
    reactions: [],
    myReaction: null,
    reaction: null,
  },
  "delete /clubs/c/check-ins/ci-24": null,
  "get /clubs/c/messages": { items: [], nextBefore: null },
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
function fakeApi(overrides: Partial<Record<string, () => unknown>> = {}): string[] {
  const calls: string[] = [];
  const table = { ...responses };
  const adapter: Adapter = (config) => {
    const key = `${config.method ?? "get"} ${config.url ?? ""}`;
    calls.push(key);
    const override = overrides[key];
    if (override) {
      return Promise.resolve({
        data: { data: { item: override() } },
        status: 200,
        statusText: "OK",
        headers: {},
        config,
      });
    }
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

/** The club's WebSocket (task 039): the latest one the page opened, which the test accepts and speaks through. */
function fakeSocket() {
  const sockets: {
    url: string;
    onopen: (() => void) | null;
    onmessage: ((e: { data: string }) => void) | null;
    onclose: ((e: { code: number }) => void) | null;
    closed: boolean;
  }[] = [];
  class Socket {
    onopen: (() => void) | null = null;
    onmessage: ((e: { data: string }) => void) | null = null;
    onclose: ((e: { code: number }) => void) | null = null;
    onerror: (() => void) | null = null;
    closed = false;
    constructor(readonly url: string) {
      sockets.push(this);
    }
    send() {
      // The page sends nothing but pings.
    }
    close() {
      this.closed = true;
    }
  }
  vi.stubGlobal("WebSocket", Socket);
  return {
    sockets,
    say: async (m: unknown) => {
      await waitFor(() => {
        expect(sockets).toHaveLength(1);
      });
      const s = sockets.at(0);
      s?.onopen?.();
      s?.onmessage?.({ data: JSON.stringify(m) });
    },
  };
}

beforeEach(() => {
  fakeStream();
  fakeSocket();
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
  }, 15_000);
});

function renderClubPage() {
  renderWithProviders(
    <Routes>
      <Route path="/clubs/:clubId" element={<ClubPage />} />
    </Routes>,
    { path: "/clubs/c" },
  );
}

describe("club page: backdate from my calendar ([C #63], US-6.2)", () => {
  /** Yesterday (24th) was forgotten; the club started before it. */
  const forgot = {
    ...history,
    days: history.days.map((d) =>
      d.date === "2026-11-24" ? { ...d, state: "missed", checkIn: null } : d,
    ),
  };
  const backdated: CheckIn = { ...yesterday, isBackdated: true, createdAt: "2026-11-25T01:00:00Z" };
  const afterBackdate = {
    ...history,
    days: history.days.map((d) =>
      d.date === "2026-11-24" ? { ...d, state: "backdated", checkIn: backdated } : d,
    ),
  };
  const open = (canBackdate = true) => ({
    "get /clubs/c/check-ins/today": () => ({
      today: "2026-11-25",
      checkIn: null,
      yesterday: { date: "2026-11-24", canBackdate, checkIn: null },
    }),
    "get /clubs/c/members/u1/history": () => forgot,
  });

  it("shows no always-on bar, only the button in yesterday's box", async () => {
    fakeApi(open());
    renderClubPage();
    const user = userEvent.setup();
    const cell = await screen.findByRole("button", { name: "อ. 24 พ.ย. 2569 ไม่ได้ทำ" });
    expect(screen.queryByText(/ย้อนหลังได้ถึงเที่ยงคืนนี้/u)).toBeNull();
    expect(screen.queryByRole("button", { name: /Check-in ย้อนหลัง/u })).toBeNull();
    await user.click(cell);
    expect(screen.getByRole("button", { name: "✓ Check-in ย้อนหลัง" })).toBeTruthy();
  });

  it("offers nothing when yesterday is out of reach", async () => {
    fakeApi(open(false));
    renderClubPage();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "อ. 24 พ.ย. 2569 ไม่ได้ทำ" }));
    expect(screen.queryByRole("button", { name: /Check-in ย้อนหลัง/u })).toBeNull();
  });

  it("opens the backdate sheet, saves yesterday and reloads the calendar", async () => {
    let saved = false;
    const calls = fakeApi({
      ...open(),
      "get /clubs/c/members/u1/history": () => (saved ? afterBackdate : forgot),
      "post /clubs/c/check-ins": () => {
        saved = true;
        return backdated;
      },
    });
    const count = (key: string) => calls.filter((c) => c === key).length;
    renderClubPage();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "อ. 24 พ.ย. 2569 ไม่ได้ทำ" }));
    await user.click(screen.getByRole("button", { name: "✓ Check-in ย้อนหลัง" }));

    const sheet = await screen.findByRole("dialog", { name: "Check-in ย้อนหลัง" });
    expect(await within(sheet).findByText("อ. 24 พ.ย. 2569")).toBeTruthy();
    const loads = count("get /clubs/c/members/u1/history");
    await user.click(within(sheet).getByRole("button", { name: "✓ Check-in" }));

    expect(await screen.findByText("Check-in ย้อนหลังสำเร็จ")).toBeTruthy();
    expect(count("post /clubs/c/check-ins")).toBe(1);
    await waitFor(() => {
      expect(count("get /clubs/c/members/u1/history")).toBeGreaterThan(loads);
    });
    // Yesterday's cell is now filled with the dashed "ย้อนหลัง" ring, and no offer is left.
    expect(
      await screen.findByRole("button", { name: "อ. 24 พ.ย. 2569 Check-in ย้อนหลัง" }),
    ).toBeTruthy();
    expect(screen.queryByRole("dialog", { name: "Check-in ย้อนหลัง" })).toBeNull();
  }, 15_000);
});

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

describe("club page: stream resync while the first load is in flight (task 053, PRD-6.2)", () => {
  it("loads again after resync instead of joining the load that may have read before subscribing", async () => {
    fakeApi();
    // The first load of the today card is still running (read the database before the subscribe).
    const answer = api.defaults.adapter as Adapter;
    let progressLoads = 0;
    api.defaults.adapter = ((config) => {
      if (`${config.method ?? "get"} ${config.url ?? ""}` === "get /clubs/c/progress") {
        progressLoads += 1;
        if (progressLoads === 1) return new Promise(() => undefined);
      }
      return answer(config);
    }) as Adapter;
    const stream = fakeStream();
    renderClubPage();
    await waitFor(() => {
      expect(progressLoads).toBe(1);
    });

    await stream.send("id: 1\nevent: ready\ndata: {}\n\n");

    // A new request starts after the resync, and what shows comes from it.
    await waitFor(() => {
      expect(progressLoads).toBe(2);
    });
    expect(await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" })).toBeTruthy();
  });
});

/** The club page with a Home route to land on; my club list holds this club. */
function renderClubPageWithHome() {
  const view = renderWithProviders(
    <Routes>
      <Route path="/clubs/:clubId" element={<ClubPage />} />
      <Route path="/home" element={<p>หน้า Home</p>} />
    </Routes>,
    { path: "/clubs/c" },
  );
  view.client.setQueryData(["clubs", "list"], { clubs: [club], maxClubs: 20 });
  return view;
}

const listedClubs = (client: ReturnType<typeof renderWithProviders>["client"]) =>
  client.getQueryData<{ clubs: { id: string }[] }>(["clubs", "list"])?.clubs.map((c) => c.id);

describe("club page: activity feed and phone tabs (task 021, PRD 6.1)", () => {
  it("shows the feed and switches between the วันนี้ and Activity tabs; Chat is not a tab any more (C #65)", async () => {
    fakeApi();
    renderClubPage();
    const user = userEvent.setup();
    await screen.findByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!");
    const todayTab = screen.getByRole("tab", { name: "☀️ วันนี้" });
    const activityTab = screen.getByRole("tab", { name: "⚡ Activity" });
    expect(screen.getAllByRole("tab")).toHaveLength(2);
    expect(screen.queryByRole("tab", { name: /Chat/ })).toBeNull();
    expect(document.getElementById("club-panel-chat")).toBeNull();
    const activityPanel = document.getElementById("club-panel-activity");
    const todayPanel = document.getElementById("club-panel-today");
    expect(todayTab.getAttribute("aria-selected")).toBe("true");
    expect(activityPanel?.className).toContain("hidden md:block");

    await user.click(activityTab);
    expect(activityTab.getAttribute("aria-selected")).toBe("true");
    expect(activityPanel?.className ?? "").not.toMatch(/(^|\s)hidden(\s|$)/);
    expect(todayPanel?.className).toContain("hidden md:block");

    // Arrow keys move between tabs.
    await user.keyboard("{ArrowLeft}");
    expect(todayTab.getAttribute("aria-selected")).toBe("true");
    expect(document.activeElement).toBe(todayTab);
    await user.keyboard("{End}");
    expect(document.activeElement).toBe(activityTab);
    await user.keyboard("{Home}");
    expect(document.activeElement).toBe(todayTab);
    expect(activityPanel?.getAttribute("role")).toBe("tabpanel");
  });

  it("pins the check-in button on phones on both tabs, with room below the cards for it and the 💬 button (PRD 7.2)", async () => {
    fakeApi();
    renderClubPage();
    const user = userEvent.setup();
    await screen.findByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!");
    const pinned = () => {
      const wrapper = screen.getByRole("button", { name: /Check-in วันนี้/ }).parentElement;
      if (!wrapper) throw new Error("no wrapper");
      return wrapper;
    };
    // fixed above the bottom menu below md, back in the header from md up
    expect(pinned().className).toContain("max-md:fixed");
    expect(pinned().className).toContain("max-md:bottom-[calc(57px+env(safe-area-inset-bottom))]");
    expect(pinned().className).not.toContain("max-md:hidden");
    expect(document.querySelector(".h-28.md\\:hidden")).not.toBeNull();
    // The 💬 button goes above the pinned bar.
    expect(screen.getByRole("button", { name: /^เปิดแชท/ }).className).toContain(
      "max-md:bottom-[calc(57px+84px+16px+env(safe-area-inset-bottom))]",
    );
    await user.click(screen.getByRole("tab", { name: "⚡ Activity" }));
    expect(pinned().className).not.toContain("max-md:hidden");
  });

  it("leaves the check-in chip in the header, with no pinned bar, once I have checked in", async () => {
    fakeApi({
      "get /clubs/c": () => ({
        ...club,
        myCheckIn: {
          ...yesterday,
          id: "ci-25",
          date: "2026-11-25",
          createdAt: "2026-11-25T06:58:00+07:00",
        },
      }),
    });
    renderClubPage();
    const chip = await screen.findByRole("button", { name: /ทำแล้ว เมื่อ/ });
    expect(screen.queryByRole("button", { name: /Check-in วันนี้/ })).toBeNull();
    const wrapper = chip.parentElement;
    expect(wrapper?.className ?? "").not.toContain("max-md:fixed");
    expect(wrapper?.className ?? "").not.toContain("max-md:bg-surface");
    expect(document.querySelector(".h-28.md\\:hidden")).toBeNull();
    // Only the 💬 button's own room is left, and it sits right above the bottom menu.
    expect(document.querySelector(".h-8.md\\:hidden")).not.toBeNull();
    expect(screen.getByRole("button", { name: /^เปิดแชท/ }).className).toContain(
      "max-md:bottom-[calc(57px+16px+env(safe-area-inset-bottom))]",
    );
  });

  it("puts the cards and Activity in one 3-column grid from 1200px, with no Chat rail (Layout D, C #65)", async () => {
    fakeApi();
    renderClubPage();
    await screen.findByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!");
    await screen.findByRole("heading", { name: /Streak/ });
    const today = document.getElementById("club-panel-today");
    const activity = document.getElementById("club-panel-activity");
    const grid = today?.parentElement;
    expect(activity?.parentElement).toBe(grid);
    expect([...(grid?.children ?? [])]).toEqual([today, activity]);
    // A stack below 1200px (as before), three equal columns and a fixed first row from it.
    expect(grid?.className).toMatch(/(^|\s)flex flex-col(\s|$)/);
    expect(grid?.className).toContain("min-[1200px]:grid");
    expect(grid?.className).toContain("min-[1200px]:grid-cols-3");
    // Row 1 is 340px tall ([C #72]); the calendar sets row 2.
    expect(grid?.className).toContain("min-[1200px]:grid-rows-[340px_auto]");
    // The วันนี้ panel adds no box there: its cards are the grid's items.
    expect(today?.className).toContain("min-[1200px]:contents");
    // Activity spans columns 2-3 of the second row, beside my calendar, and fills it
    // without making the row taller (the calendar sets the height).
    expect(activity?.className).toContain("min-[1200px]:col-span-2");
    expect(activity?.className).toContain("min-[1200px]:col-start-2");
    expect(activity?.className).toContain("min-[1200px]:row-start-2");
    expect(activity?.className).toContain("min-[1200px]:relative");
    expect(activity?.firstElementChild?.className).toContain("min-[1200px]:absolute");
    expect(activity?.firstElementChild?.className).toContain("min-[1200px]:inset-0");
    expect(
      screen.getByRole("heading", { name: "⚡ Activity" }).closest("section")?.className,
    ).toContain("min-[1200px]:h-full");
    // No chat card on the page: Chat is the floating button's popup, closed.
    expect(screen.queryByRole("heading", { name: "💬 Chat" })).toBeNull();
    expect(document.getElementById("club-chat-popup")?.hidden).toBe(true);
  });

  it("starts with Chat closed, also after moving to another club (US-10.1 AC12, C #65)", async () => {
    const d = (path: string) => path.replace("/clubs/c", "/clubs/d");
    const other: Record<string, () => unknown> = {};
    for (const [key, value] of Object.entries(responses)) {
      if (key.includes("/clubs/c"))
        other[d(key)] = () => (key === "get /clubs/c" ? { ...club, id: "d", name: "วิ่ง" } : value);
    }
    fakeApi(other);
    renderWithProviders(
      <Routes>
        <Route
          path="/clubs/:clubId"
          element={
            <>
              <ClubPage />
              <Link to="/clubs/d">ไป Club วิ่ง</Link>
            </>
          }
        />
      </Routes>,
      { path: "/clubs/c" },
    );
    const user = userEvent.setup();
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    const fab = () => screen.getByRole("button", { name: /^เปิดแชท/ });
    expect(fab().getAttribute("aria-expanded")).toBe("false");
    await user.click(fab());
    expect(fab().getAttribute("aria-expanded")).toBe("true");
    await user.click(screen.getByRole("link", { name: "ไป Club วิ่ง" }));
    expect(await screen.findByRole("heading", { level: 1, name: /วิ่ง/ })).toBeTruthy();
    expect(fab().getAttribute("aria-expanded")).toBe("false");
    expect(document.getElementById("club-chat-popup")?.hidden).toBe(true);
  });

  it("shows both panels as plain sections from md up, where the tabs are hidden", async () => {
    vi.stubGlobal("matchMedia", (query: string) => ({
      matches: query === "(min-width: 48rem)",
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
    try {
      fakeApi();
      renderClubPage();
      await screen.findByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!");
      expect(screen.queryAllByRole("tabpanel")).toHaveLength(0);
      expect(
        document.getElementById("club-panel-activity")?.getAttribute("aria-labelledby"),
      ).toBeNull();
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("puts a friend's check-in from the stream on top of the feed (US-9.1 AC3)", async () => {
    const calls = fakeApi();
    const stream = fakeStream();
    renderClubPage();
    await screen.findByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!");
    await stream.send("id: 1\nevent: ready\ndata: {}\n\n");
    await waitFor(() => {
      expect(calls.filter((c) => c === "get /clubs/c/activities").length).toBeGreaterThanOrEqual(2);
    });
    await stream.send(
      'id: 2\nevent: checkin.created\ndata: {"memberId":"u2","checkInId":"ci-7","date":"2026-11-25","activityId":"7"}\n\n',
    );
    const feed = await screen.findByRole("list", { name: "รายการ Activity" });
    expect(feed.textContent).toContain("แฟน");
    expect(feed.textContent).toContain("“วิ่งแล้ว”");
    expect(calls).toContain("get /clubs/c/activities/7");
  });
});

describe("club page: club events from the stream (task 022, RT-S2)", () => {
  it("changes the header and shows the pending-goal bar and the item when the owner edits the club", async () => {
    let current: unknown = club;
    const calls = fakeApi({ "get /clubs/c": () => current });
    const stream = fakeStream();
    renderClubPage();
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    await screen.findByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!");
    await stream.send("id: 1\nevent: ready\ndata: {}\n\n");
    await waitFor(() => {
      expect(calls.filter((c) => c === "get /clubs/c").length).toBeGreaterThanOrEqual(2);
    });
    expect(screen.queryByText("จะเปลี่ยนเป็น", { exact: false })).toBeNull();

    current = {
      ...club,
      name: "อ่านเล่ม",
      emoji: "📖",
      pendingGoal: { type: "weekly", target: 3, effectiveFrom: "2026-11-29" },
    };
    await stream.send('id: 2\nevent: club.updated\ndata: {"memberId":"u1","activityId":"9"}\n\n');

    expect(await screen.findByRole("heading", { name: /อ่านเล่ม/ })).toBeTruthy();
    expect((await screen.findByRole("status")).textContent).toContain(
      "ตั้งแต่ อา. 29 พ.ย. 2569 เป้าของ Club จะเปลี่ยนเป็น 📆 อย่างน้อย 3 ครั้ง/สัปดาห์",
    );
    const feed = await screen.findByRole("list", { name: "รายการ Activity" });
    expect(feed.textContent).toContain("มายด์ (คุณ) แก้ข้อมูล Club: ชื่อ, Emoji");
    expect(calls).toContain("get /clubs/c/activities/9");
  });

  it("refetches the today card, the club and the feed when a member joins", async () => {
    const calls = fakeApi();
    const stream = fakeStream();
    const count = (key: string) => calls.filter((c) => c === key).length;
    renderClubPage();
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    await stream.send("id: 1\nevent: ready\ndata: {}\n\n");
    await waitFor(() => {
      expect(count("get /clubs/c")).toBeGreaterThanOrEqual(2);
    });
    const progressLoads = count("get /clubs/c/progress");
    const clubLoads = count("get /clubs/c");
    const feedLoads = count("get /clubs/c/activities");

    await stream.send('id: 2\nevent: member.joined\ndata: {"memberId":"u2","activityId":"11"}\n\n');
    await waitFor(() => {
      expect(count("get /clubs/c/progress")).toBe(progressLoads + 1);
    });
    await waitFor(() => {
      expect(count("get /clubs/c/activities")).toBe(feedLoads + 1);
    });
    expect(count("get /clubs/c")).toBe(clubLoads + 1);
  });
});

describe("club page: access lost while it is open (US-5.1 AC3, US-5.3 AC3, E6, task 049)", () => {
  it.each([
    ["access.revoked", '{"reason":"removed"}', "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว"],
    ["access.revoked", '{"reason":"left"}', "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว"],
    ["club.deleted", "{}", "Club นี้ถูกลบแล้ว"],
  ])(
    "%s %s: says so, drops the club from my list and goes Home on ตกลง",
    async (event, data, title) => {
      fakeApi();
      const stream = fakeStream();
      const { client } = renderClubPageWithHome();
      await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
      await stream.send("id: 1\nevent: ready\ndata: {}\n\n");

      await stream.send(`id: 1\nevent: ${event}\ndata: ${data}\n\n`);

      const dialog = await screen.findByRole("dialog", { name: title });
      expect(within(dialog).getByText("ระบบจะพาคุณกลับหน้าแรก")).toBeTruthy();
      // The club leaves the left menu and Home at once, and the page behind is gone.
      expect(listedClubs(client)).toEqual([]);
      expect(screen.queryByRole("heading", { name: "☀️ วันนี้ของ Club" })).toBeNull();

      await userEvent.setup().click(within(dialog).getByRole("button", { name: "ตกลง" }));
      expect(await screen.findByText("หน้า Home")).toBeTruthy();
      expect(client.getQueryData(["clubs", "detail", "c"])).toBeUndefined();
    },
  );

  it("goes Home when the dialog is closed with ✕ too", async () => {
    fakeApi();
    const stream = fakeStream();
    renderClubPageWithHome();
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    await stream.send("id: 1\nevent: club.deleted\ndata: {}\n\n");
    const dialog = await screen.findByRole("dialog", { name: "Club นี้ถูกลบแล้ว" });
    await userEvent.setup().click(within(dialog).getByRole("button", { name: "ปิด" }));
    expect(await screen.findByText("หน้า Home")).toBeTruthy();
  });

  it("refetches the today card and the club when another member leaves or is removed", async () => {
    const calls = fakeApi();
    const stream = fakeStream();
    const count = (key: string) => calls.filter((c) => c === key).length;
    renderClubPage();
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    await stream.send("id: 1\nevent: ready\ndata: {}\n\n");
    await waitFor(() => {
      expect(count("get /clubs/c")).toBeGreaterThanOrEqual(2);
    });
    const progressLoads = count("get /clubs/c/progress");
    const clubLoads = count("get /clubs/c");

    await stream.send('id: 2\nevent: member.left\ndata: {"memberId":"u2"}\n\n');
    await waitFor(() => {
      expect(count("get /clubs/c/progress")).toBe(progressLoads + 1);
    });
    expect(count("get /clubs/c")).toBe(clubLoads + 1);
    await stream.send('id: 3\nevent: member.removed\ndata: {"memberId":"u3"}\n\n');
    await waitFor(() => {
      expect(count("get /clubs/c/progress")).toBe(progressLoads + 2);
    });
  });

  it("leaving in this tab shows the leave flow's toast and Home, not the revoked dialog", async () => {
    const calls = fakeApi();
    const answered = api.defaults.adapter as Adapter;
    let finishLeave: () => void = () => undefined;
    api.defaults.adapter = ((config) => {
      if (config.method === "get" && config.url === "/clubs/c") {
        calls.push("get /clubs/c");
        return Promise.resolve({
          data: { data: { item: { ...club, role: "member" } } },
          status: 200,
          statusText: "OK",
          headers: {},
          config,
        });
      }
      if (config.method === "post" && config.url === "/clubs/c/leave") {
        return new Promise((resolve) => {
          finishLeave = () => {
            resolve({
              data: { data: { item: {} } },
              status: 200,
              statusText: "OK",
              headers: {},
              config,
            });
          };
        });
      }
      return answered(config);
    }) as Adapter;
    const stream = fakeStream();
    renderClubPageWithHome();
    const user = userEvent.setup();
    await stream.send("id: 1\nevent: ready\ndata: {}\n\n");
    await user.click(await screen.findByRole("button", { name: "เมนูเพิ่มเติม" }));
    await user.click(screen.getByRole("button", { name: "🚪 ออกจาก Club" }));
    const confirm = screen.getByRole("dialog", { name: "ออกจาก 📚 อ่านหนังสือ?" });
    await user.click(within(confirm).getByRole("button", { name: "ออกจาก Club" }));

    // The server cuts this tab's stream before the leave request answers.
    await stream.send('id: 1\nevent: access.revoked\ndata: {"reason":"left"}\n\n');
    await new Promise((r) => setTimeout(r, 20));
    finishLeave();

    expect(await screen.findByText("หน้า Home")).toBeTruthy();
    expect(screen.getByText("ออกจาก Club แล้ว")).toBeTruthy();
    expect(screen.queryByRole("dialog", { name: "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว" })).toBeNull();
  });
});

describe("club page: the club's WebSocket (task 039)", () => {
  it("opens one socket for the club and closes it when leaving the page", async () => {
    fakeApi();
    const socket = fakeSocket();
    renderClubPage();
    await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });
    await waitFor(() => {
      expect(socket.sockets).toHaveLength(1);
    });
    expect(socket.sockets.at(0)?.url).toMatch(/^ws:\/\/[^/]+\/api\/clubs\/c\/ws$/);
    cleanup();
    expect(socket.sockets.at(0)?.closed).toBe(true);
  });

  it.each([
    ["access.revoked", { reason: "removed" }, "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว"],
    ["club.deleted", {}, "Club นี้ถูกลบแล้ว"],
  ])(
    "%s on the socket shows the same dialog as the stream's (RT-W9, E5)",
    async (type, payload, title) => {
      fakeApi();
      const socket = fakeSocket();
      renderClubPageWithHome();
      await screen.findByRole("heading", { name: "☀️ วันนี้ของ Club" });

      await socket.say({ type, payload });

      const dialog = await screen.findByRole("dialog", { name: title });
      await userEvent.setup().click(within(dialog).getByRole("button", { name: "ตกลง" }));
      expect(await screen.findByText("หน้า Home")).toBeTruthy();
    },
  );
});

describe("club page: check in today from my calendar ([C #66], US-6.1 AC1.3.1)", () => {
  const todayCheckIn: CheckIn = {
    ...yesterday,
    id: "ci-25",
    date: "2026-11-25",
    createdAt: "2026-11-25T01:00:00Z",
  };
  const afterCheckIn = {
    ...history,
    days: history.days.map((d) =>
      d.date === "2026-11-25" ? { ...d, state: "today", checkIn: todayCheckIn } : d,
    ),
  };
  const TODAY_CELL = "พ. 25 พ.ย. 2569 วันนี้";
  const box = () => screen.getByRole("group", { name: "รายละเอียด พ. 25 พ.ย. 2569" });

  it("opens today's sheet from the box, saves, reloads the calendar and the header chip", async () => {
    let saved = false;
    const calls = fakeApi({
      "get /clubs/c": () => ({ ...club, myCheckIn: saved ? todayCheckIn : null }),
      "get /clubs/c/members/u1/history": () => (saved ? afterCheckIn : history),
      "post /clubs/c/check-ins": () => {
        saved = true;
        return todayCheckIn;
      },
    });
    const count = (key: string) => calls.filter((c) => c === key).length;
    renderClubPage();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: TODAY_CELL }));
    await user.click(within(box()).getByRole("button", { name: "✓ Check-in วันนี้" }));

    const sheet = await screen.findByRole("dialog", { name: "Check-in วันนี้" });
    expect(await within(sheet).findByText("พ. 25 พ.ย. 2569")).toBeTruthy();
    const loads = count("get /clubs/c/members/u1/history");
    await user.click(within(sheet).getByRole("button", { name: "✓ Check-in" }));

    expect(await screen.findByText("Check-in สำเร็จ")).toBeTruthy();
    expect(count("post /clubs/c/check-ins")).toBe(1);
    await waitFor(() => {
      expect(count("get /clubs/c/members/u1/history")).toBeGreaterThan(loads);
    });
    // The header says it is done, nothing is left open, and today's cell now opens the edit/cancel popup.
    expect(await screen.findByRole("button", { name: /✅ ทำแล้ว เมื่อ/u })).toBeTruthy();
    expect(screen.queryByRole("dialog", { name: "Check-in วันนี้" })).toBeNull();
    expect(screen.queryByRole("group", { name: /รายละเอียด/u })).toBeNull();
    await user.click(screen.getByRole("button", { name: TODAY_CELL }));
    expect(await screen.findByRole("button", { name: "✏️ แก้ข้อความ" })).toBeTruthy();
  }, 15_000);

  it("keeps the ✅ ทำแล้ว chip opening today's popup once I have checked in", async () => {
    fakeApi({
      "get /clubs/c": () => ({ ...club, myCheckIn: todayCheckIn }),
      "get /clubs/c/members/u1/history": () => afterCheckIn,
    });
    renderClubPage();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: /✅ ทำแล้ว เมื่อ/u }));
    // No "✓ Check-in วันนี้" anywhere: the cell is already done.
    expect(screen.queryByRole("button", { name: "✓ Check-in วันนี้" })).toBeNull();
  });
});
