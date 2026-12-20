// @vitest-environment jsdom
import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import type { PeriodProgress } from "@/types/progress";
import * as progressApi from "../api/progress-api";
import type {
  ClubProgress,
  DayState,
  HistoryPeriod,
  MemberHistory,
  MemberSummary,
} from "../api/progress-api";
import { ClubToday } from "./club-today";

vi.mock("../api/progress-api");

const member = (id: string, displayName: string, isMe = false): MemberSummary => ({
  id,
  displayName,
  avatarUrl: null,
  isMe,
});
const mind = member("u1", "มายด์", true);
const ton = member("u2", "ต้น");
const fan = member("u3", "แฟน");

const prog = (current: number, longest: number): PeriodProgress => ({
  goalType: "weekly",
  count: 1,
  target: 3,
  missing: 2,
  daysLeft: 4,
  reached: false,
  badge: "",
  checkedInToday: false,
  streak: { current, longest, goalType: "weekly" },
});

const progress: ClubProgress = {
  today: "2026-11-25",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-01" },
  periodEnd: "2026-11-28",
  daysLeft: 4,
  memberCount: 3,
  reachedCount: 0,
  checkedIn: [],
  notCheckedIn: [mind, ton, fan],
  members: [
    { member: mind, progress: prog(5, 7) },
    { member: ton, progress: prog(3, 4) },
    { member: fan, progress: prog(9, 9) },
  ],
  longestStreak: { member: fan, longest: 9, goalType: "weekly" },
};

type HistoryDay = MemberHistory["days"][number];

const checkIn = (date: string, createdAt: string, isBackdated = false): CheckIn => ({
  id: `ci-${date}`,
  date,
  message: null,
  isBackdated,
  hasPhoto: false,
  editedAt: null,
  createdAt,
});

/** November 2026 (1 Nov is a Sunday) with every day state; today is Wed 25. */
function november(who: MemberSummary, overrides: Partial<MemberHistory> = {}): MemberHistory {
  const special: Partial<
    Record<number, { state: DayState; checkIn: CheckIn | null; overGoal?: boolean }>
  > = {
    2: { state: "checked_in", checkIn: checkIn("2026-11-02", "2026-11-02T00:10:00Z") },
    9: { state: "backdated", checkIn: checkIn("2026-11-09", "2026-11-10T03:00:00Z", true) },
    23: { state: "backdated", checkIn: checkIn("2026-11-23", "2026-11-24T03:00:00Z", true) },
    24: {
      state: "checked_in",
      checkIn: checkIn("2026-11-24", "2026-11-24T00:10:00Z"),
      overGoal: true,
    },
    25: { state: "today", checkIn: null },
  };
  const days = Array.from({ length: 30 }, (_, i): HistoryDay => {
    const n = i + 1;
    const date = `2026-11-${String(n).padStart(2, "0")}`;
    const s = special[n];
    if (s) return { date, overGoal: false, ...s };
    return { date, state: n > 25 ? "future" : "missed", checkIn: null, overGoal: false };
  });
  const week = (
    start: string,
    end: string,
    count: number,
    extra: Partial<HistoryPeriod> = {},
  ): HistoryPeriod => ({
    goalType: "weekly",
    start,
    end,
    count,
    target: 3,
    partial: false,
    reached: count >= 3,
    status: count >= 3 ? "met" : "missed",
    ...extra,
  });
  return {
    member: who,
    today: "2026-11-25",
    month: "2026-11",
    firstMonth: "2026-10",
    lastMonth: "2026-11",
    days,
    periods: [
      week("2026-11-01", "2026-11-07", 3),
      week("2026-11-08", "2026-11-14", 2),
      week("2026-11-22", "2026-11-28", 1, { status: "active" }),
    ],
    streak: { current: 5, longest: 7, goalType: "weekly" },
    ...overrides,
  };
}

function october(who: MemberSummary): MemberHistory {
  const days = Array.from({ length: 31 }, (_, i): HistoryDay => ({
    date: `2026-10-${String(i + 1).padStart(2, "0")}`,
    state: i < 20 ? "not_member" : "missed",
    overGoal: false,
    checkIn: null,
  }));
  return { ...november(who), month: "2026-10", days, periods: [] };
}

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

function section(name: string) {
  const heading = screen.getByRole("heading", { level: 2, name });
  const el = heading.closest("section");
  if (!el) throw new Error("section not found");
  return el;
}

async function renderMyCalendar(history = november(mind), onCancelCheckIn = vi.fn()) {
  vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
  vi.mocked(progressApi.getMemberHistory).mockResolvedValue(history);
  renderWithProviders(<ClubToday clubId="c" onCancelCheckIn={onCancelCheckIn} />);
  await screen.findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
  return { calendar: section("📅 ปฏิทินของฉัน"), onCancelCheckIn };
}

describe("my history calendar", () => {
  it("loads my own month with my streak", async () => {
    const { calendar } = await renderMyCalendar();
    expect(progressApi.getMemberHistory).toHaveBeenCalledWith("c", "u1", undefined);
    expect(calendar.textContent).toContain("🔥 Streak 5 สัปดาห์");
  });

  it("shows every day state", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(
      november(mind, {
        days: november(mind).days.map((d) =>
          d.date === "2026-11-01" ? { ...d, state: "not_member" } : d,
        ),
      }),
    );
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    const calendar = section("📅 ปฏิทินของฉัน");
    for (const name of [
      "อา. 1 พ.ย. 2569 ยังไม่ได้เป็นสมาชิก",
      "จ. 2 พ.ย. 2569 Check-in แล้ว",
      "จ. 9 พ.ย. 2569 Check-in ย้อนหลัง",
      "อ. 3 พ.ย. 2569 ไม่ได้ทำ",
      "พ. 25 พ.ย. 2569 วันนี้",
    ]) {
      expect(within(calendar).getByRole("button", { name })).toBeTruthy();
    }
    // Days after today are shown but can't be tapped.
    expect(within(calendar).queryByRole("button", { name: /พฤ. 26 พ.ย. 2569/u })).toBeNull();
    expect(within(calendar).getByText("พฤ. 26 พ.ย. 2569 ยังไม่ถึง")).toBeTruthy();
    expect(calendar.textContent).toContain("ยังไม่ได้เป็นสมาชิก");
  });

  it("shows each week's result under the month", async () => {
    const { calendar } = await renderMyCalendar();
    const weeks = within(calendar).getByRole("list", { name: "ผลรายสัปดาห์" });
    expect(
      within(weeks)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual([
      expect.stringContaining("สัปดาห์ 1 ✅ 3/3"),
      expect.stringContaining("สัปดาห์ 2 ❌ 2/3"),
      expect.stringContaining("สัปดาห์นี้ ⏳ 1/3"),
    ]);
    expect(weeks.textContent).toContain("ไม่ถึงเป้า 2/3 ครั้ง");
  });

  it("numbers weeks by their row in the calendar, not by how many results there are", async () => {
    // Left in week 2 and rejoined on Thu 19 Nov: week 2 has no result.
    const { calendar } = await renderMyCalendar(
      november(mind, {
        periods: [
          {
            goalType: "weekly",
            start: "2026-11-01",
            end: "2026-11-07",
            count: 3,
            target: 3,
            partial: false,
            reached: true,
            status: "met",
          },
          {
            goalType: "weekly",
            start: "2026-11-19",
            end: "2026-11-21",
            count: 2,
            target: 2,
            partial: true,
            reached: true,
            status: "met",
          },
          {
            goalType: "weekly",
            start: "2026-11-22",
            end: "2026-11-28",
            count: 1,
            target: 3,
            partial: false,
            reached: false,
            status: "active",
          },
        ],
      }),
    );
    const weeks = within(calendar).getByRole("list", { name: "ผลรายสัปดาห์" });
    expect(
      within(weeks)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual([
      expect.stringContaining("สัปดาห์ 1 ✅ 3/3"),
      expect.stringContaining("สัปดาห์ 3 ✅ 2/2"),
      expect.stringContaining("สัปดาห์นี้ ⏳ 1/3"),
    ]);
  });

  it("counts a week that began last month as this month's first week", async () => {
    const december: MemberHistory = {
      ...november(mind),
      today: "2026-12-09",
      month: "2026-12",
      lastMonth: "2026-12",
      days: Array.from({ length: 31 }, (_, i): HistoryDay => ({
        date: `2026-12-${String(i + 1).padStart(2, "0")}`,
        state: i === 8 ? "today" : i > 8 ? "future" : "missed",
        overGoal: false,
        checkIn: null,
      })),
      periods: [
        {
          goalType: "weekly",
          start: "2026-11-29",
          end: "2026-12-05",
          count: 3,
          target: 3,
          partial: false,
          reached: true,
          status: "met",
        },
        {
          goalType: "weekly",
          start: "2026-12-06",
          end: "2026-12-12",
          count: 0,
          target: 3,
          partial: false,
          reached: false,
          status: "active",
        },
      ],
    };
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(december);
    renderWithProviders(<ClubToday clubId="c" />);
    const weeks = await screen.findByRole("list", { name: "ผลรายสัปดาห์" });
    expect(weeks.textContent).toContain("สัปดาห์ 1 ✅ 3/3");
    expect(weeks.textContent).toContain("สัปดาห์นี้ ⏳ 0/3");
  });

  it("checks my calendar again every minute so yesterday's ยกเลิก goes away after midnight", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      await renderMyCalendar();
      const calls = vi.mocked(progressApi.getMemberHistory).mock.calls.length;
      await act(() => vi.advanceTimersByTimeAsync(60_000));
      await waitFor(() => {
        expect(vi.mocked(progressApi.getMemberHistory).mock.calls.length).toBeGreaterThan(calls);
      });
    } finally {
      vi.useRealTimers();
    }
  });

  it("shows a monthly goal as one bar for the month", async () => {
    await renderMyCalendar(
      november(mind, {
        periods: [
          {
            goalType: "monthly",
            start: "2026-11-01",
            end: "2026-11-30",
            count: 4,
            target: 8,
            partial: false,
            reached: false,
            status: "active",
          },
        ],
      }),
    );
    const calendar = section("📅 ปฏิทินของฉัน");
    expect(calendar.textContent).toContain("เดือนนี้ ⏳");
    expect(calendar.textContent).toContain("4/8 ครั้ง");
    expect(within(calendar).queryByRole("list", { name: "ผลรายสัปดาห์" })).toBeNull();
  });

  it("starts February on the right weekday with 28 days", async () => {
    const feb: MemberHistory = {
      ...november(mind),
      today: "2027-02-10",
      month: "2027-02",
      lastMonth: "2027-02",
      periods: [],
      days: Array.from({ length: 28 }, (_, i): HistoryDay => ({
        date: `2027-02-${String(i + 1).padStart(2, "0")}`,
        state: i === 9 ? "today" : i > 9 ? "future" : "missed",
        overGoal: false,
        checkIn: null,
      })),
    };
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(feb);
    renderWithProviders(<ClubToday clubId="c" />);
    const grid = await screen.findByRole("list", { name: "ปฏิทิน กุมภาพันธ์ 2570" });
    // 1 Feb 2027 is a Monday: one blank Sunday, then 28 days.
    expect(within(grid).getAllByRole("listitem")).toHaveLength(28);
    expect(grid.children).toHaveLength(29);
    expect(grid.children[0].textContent).toBe("");
    const first = grid.children[1];
    if (!(first instanceof HTMLElement)) throw new Error("no first day");
    expect(within(first).getByRole("button", { name: "จ. 1 ก.พ. 2570 ไม่ได้ทำ" })).toBeTruthy();
  });

  it("moves to earlier months but not before my first month or after this month", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockImplementation((_c, _m, month) =>
      Promise.resolve(month === "2026-10" ? october(mind) : november(mind)),
    );
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    const calendar = section("📅 ปฏิทินของฉัน");
    const next = within(calendar).getByRole("button", { name: "เดือนถัดไป" });
    const prev = within(calendar).getByRole("button", { name: "เดือนก่อน" });
    expect(next).toHaveProperty("disabled", true);
    expect(prev).toHaveProperty("disabled", false);

    const user = userEvent.setup();
    await user.click(prev);
    expect(await within(calendar).findByRole("heading", { name: "ตุลาคม 2569" })).toBeTruthy();
    expect(progressApi.getMemberHistory).toHaveBeenLastCalledWith("c", "u1", "2026-10");
    expect(within(calendar).getByRole("button", { name: "เดือนก่อน" })).toHaveProperty(
      "disabled",
      true,
    );
    expect(
      within(calendar).getByRole("button", { name: "อา. 4 ต.ค. 2569 ยังไม่ได้เป็นสมาชิก" }),
    ).toBeTruthy();

    await user.click(within(calendar).getByRole("button", { name: "เดือนถัดไป" }));
    expect(await within(calendar).findByRole("heading", { name: "พฤศจิกายน 2569" })).toBeTruthy();
  });

  it("starts a new month at its first day when the phone's sideways scroll was moved (PRD 7.2)", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockImplementation((_c, _m, month) =>
      Promise.resolve(month === "2026-10" ? october(mind) : november(mind)),
    );
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    const calendar = section("📅 ปฏิทินของฉัน");
    const scroller = calendar.querySelector("[data-calendar-scroll]");
    if (!(scroller instanceof HTMLElement)) throw new Error("no scroll box");
    expect(scroller.className).toContain("max-md:overflow-x-auto");
    scroller.scrollLeft = 24;
    expect(scroller.scrollLeft).toBe(24);
    const user = userEvent.setup();
    await user.click(within(calendar).getByRole("button", { name: "เดือนก่อน" }));
    expect(scroller.scrollLeft).toBe(0);
  });

  it("shows a loading state, then an error with a retry", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    let fail: (e: unknown) => void = () => undefined;
    vi.mocked(progressApi.getMemberHistory)
      .mockReturnValueOnce(
        new Promise((_, reject) => {
          fail = reject;
        }),
      )
      .mockResolvedValueOnce(november(mind));
    renderWithProviders(<ClubToday clubId="c" />);
    expect(await screen.findByLabelText("กำลังโหลดปฏิทิน")).toBeTruthy();
    fail(makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด"));
    const alert = await within(section("📅 ปฏิทินของฉัน")).findByRole("alert");
    expect(alert.textContent).toContain("โหลดปฏิทินไม่สำเร็จ");
    await userEvent.setup().click(within(alert).getByRole("button", { name: "ลองใหม่" }));
    expect(await screen.findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" })).toBeTruthy();
  });
});

describe("cancelling and editing from my calendar's popup ([C #42], [C #52])", () => {
  it("offers ยกเลิก Check-in on yesterday's normal check-in and hands it to the page", async () => {
    const { onCancelCheckIn } = await renderMyCalendar();
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "อ. 24 พ.ย. 2569 Check-in แล้ว" }));
    const popup = await screen.findByRole("dialog", { name: "อ. 24 พ.ย. 2569" });
    // US-6.1 AC3: the 24th came after the week's goal was reached.
    expect(popup.textContent).toContain("✅ Check-in เมื่อ 07:10 น. · เกินเป้า ✨");
    expect(within(popup).queryByRole("button", { name: "✏️ แก้ข้อความ" })).toBeNull();
    await user.click(within(popup).getByRole("button", { name: "ยกเลิก Check-in" }));
    expect(onCancelCheckIn).toHaveBeenCalledWith(
      expect.objectContaining({ id: "ci-2026-11-24" }),
      true,
    );
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("offers ยกเลิก Check-in on a backdated yesterday too", async () => {
    const history = november(mind, {
      days: november(mind).days.map((d) =>
        d.date === "2026-11-24"
          ? { ...d, state: "backdated", checkIn: checkIn(d.date, "2026-11-25T01:00:00Z", true) }
          : d,
      ),
    });
    const { onCancelCheckIn } = await renderMyCalendar(history);
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "อ. 24 พ.ย. 2569 Check-in ย้อนหลัง" }));
    const popup = await screen.findByRole("dialog", { name: "อ. 24 พ.ย. 2569" });
    await user.click(within(popup).getByRole("button", { name: "ยกเลิก Check-in" }));
    expect(onCancelCheckIn).toHaveBeenCalledWith(
      expect.objectContaining({ id: "ci-2026-11-24" }),
      true,
    );
  });

  it("offers แก้ข้อความ and ยกเลิก Check-in on today's check-in", async () => {
    const onEditCheckIn = vi.fn();
    const onCancelCheckIn = vi.fn();
    const history = november(mind, {
      days: november(mind).days.map((d) =>
        d.date === "2026-11-25" ? { ...d, checkIn: checkIn(d.date, "2026-11-25T01:00:00Z") } : d,
      ),
    });
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(history);
    renderWithProviders(
      <ClubToday clubId="c" onCancelCheckIn={onCancelCheckIn} onEditCheckIn={onEditCheckIn} />,
    );
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "พ. 25 พ.ย. 2569 วันนี้" }));
    let popup = await screen.findByRole("dialog", { name: "พ. 25 พ.ย. 2569" });
    await user.click(within(popup).getByRole("button", { name: "✏️ แก้ข้อความ" }));
    expect(onEditCheckIn).toHaveBeenCalledWith(expect.objectContaining({ id: "ci-2026-11-25" }));
    expect(screen.queryByRole("dialog")).toBeNull();

    await user.click(screen.getByRole("button", { name: "พ. 25 พ.ย. 2569 วันนี้" }));
    popup = await screen.findByRole("dialog", { name: "พ. 25 พ.ย. 2569" });
    await user.click(within(popup).getByRole("button", { name: "ยกเลิก Check-in" }));
    expect(onCancelCheckIn).toHaveBeenCalledWith(
      expect.objectContaining({ id: "ci-2026-11-25" }),
      false,
    );
  });

  it("opens today's popup when the page asks (the ✅ ทำแล้ว chip)", async () => {
    const history = november(mind, {
      days: november(mind).days.map((d) =>
        d.date === "2026-11-25" ? { ...d, checkIn: checkIn(d.date, "2026-11-25T01:00:00Z") } : d,
      ),
    });
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(history);
    function Page() {
      const [open, setOpen] = useState(0);
      return (
        <>
          <button
            type="button"
            onClick={() => {
              setOpen((n) => n + 1);
            }}
          >
            chip
          </button>
          <ClubToday
            clubId="c"
            onCancelCheckIn={vi.fn()}
            onEditCheckIn={vi.fn()}
            openToday={open}
          />
        </>
      );
    }
    renderWithProviders(<Page />);
    await screen.findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    expect(screen.queryByRole("dialog")).toBeNull();
    await userEvent.setup().click(screen.getByRole("button", { name: "chip" }));
    expect(await screen.findByRole("dialog", { name: "พ. 25 พ.ย. 2569" })).toBeTruthy();
  });

  it("has no ยกเลิก on older days or on today before checking in", async () => {
    const { calendar } = await renderMyCalendar();
    const user = userEvent.setup();
    for (const name of ["จ. 2 พ.ย. 2569 Check-in แล้ว", "พ. 25 พ.ย. 2569 วันนี้"]) {
      await user.click(within(calendar).getByRole("button", { name }));
      expect(within(calendar).getByRole("status")).toBeTruthy();
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(screen.queryByRole("button", { name: /ยกเลิก/u })).toBeNull();
    }
    expect(within(calendar).getByRole("status").textContent).toContain("⏳ วันนี้ยังไม่ได้ Check-in");
  });
});

describe("a friend's calendar ([C #34])", () => {
  it("opens from their row as a read-only modal", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockImplementation((_c, memberId) =>
      Promise.resolve(memberId === "u2" ? november(ton) : november(mind)),
    );
    renderWithProviders(<ClubToday clubId="c" onCancelCheckIn={vi.fn()} />);
    const box = await screen.findByRole("list", { name: "ความคืบหน้าสัปดาห์นี้ของสมาชิก" });
    // My own row is not a button: my calendar is already on the page.
    expect(within(box).queryByRole("button", { name: /มายด์/u })).toBeNull();

    const user = userEvent.setup();
    await user.click(within(box).getByRole("button", { name: /ต้น/u }));
    const dialog = await screen.findByRole("dialog", { name: "📅 ปฏิทินของต้น" });
    // Focus moves into the modal even while the calendar is still loading.
    expect(dialog.contains(document.activeElement)).toBe(true);
    expect(dialog.textContent).toContain("🔥 3 สัปดาห์ · ยาวสุด 4 สัปดาห์");
    expect(progressApi.getMemberHistory).toHaveBeenCalledWith("c", "u2", undefined);
    await within(dialog).findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });

    await user.click(within(dialog).getByRole("button", { name: "อ. 24 พ.ย. 2569 Check-in แล้ว" }));
    expect(within(dialog).getByRole("status").textContent).toContain("✅ Check-in เมื่อ 07:10 น.");
    await user.click(within(dialog).getByRole("button", { name: "จ. 2 พ.ย. 2569 Check-in แล้ว" }));
    expect(within(dialog).getByRole("status").textContent).not.toContain("เกินเป้า");
    expect(within(dialog).queryByRole("button", { name: "ยกเลิก" })).toBeNull();

    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("moves focus into the modal when reopened from cache with both arrows disabled", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockImplementation((_c, memberId) =>
      Promise.resolve({
        ...november(memberId === "u2" ? ton : mind),
        firstMonth: "2026-11",
      }),
    );
    renderWithProviders(<ClubToday clubId="c" />);
    const box = await screen.findByRole("list", { name: "ความคืบหน้าสัปดาห์นี้ของสมาชิก" });
    const user = userEvent.setup();
    await user.click(within(box).getByRole("button", { name: /ต้น/u }));
    let dialog = await screen.findByRole("dialog", { name: "📅 ปฏิทินของต้น" });
    await within(dialog).findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    await user.keyboard("{Escape}");

    await user.click(within(box).getByRole("button", { name: /ต้น/u }));
    dialog = await screen.findByRole("dialog", { name: "📅 ปฏิทินของต้น" });
    expect(within(dialog).getByRole("button", { name: "เดือนก่อน" })).toHaveProperty(
      "disabled",
      true,
    );
    expect(dialog.contains(document.activeElement)).toBe(true);
  });

  it("keeps each row button's content to phrasing elements (valid HTML)", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(november(mind));
    renderWithProviders(<ClubToday clubId="c" />);
    const box = await screen.findByRole("list", { name: "ความคืบหน้าสัปดาห์นี้ของสมาชิก" });
    for (const button of within(box).getAllByRole("button")) {
      expect(button.querySelector("div, p, ul, section")).toBeNull();
    }
  });
});

describe("what a check-in said on a tapped day ([C #50], [C #51])", () => {
  function withCheckIns(who: MemberSummary): MemberHistory {
    const base = november(who);
    return {
      ...base,
      days: base.days.map((d) => {
        if (d.date === "2026-11-24" && d.checkIn) {
          return {
            ...d,
            checkIn: {
              ...d.checkIn,
              message: "วิ่ง 5 กม. 🏃",
              hasPhoto: true,
              editedAt: "2026-11-24T01:00:00Z",
            },
          };
        }
        if (d.date === "2026-11-23" && d.checkIn) {
          return { ...d, checkIn: { ...d.checkIn, message: "ลืมกดเมื่อวาน" } };
        }
        return d;
      }),
    };
  }

  async function openFriend() {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockImplementation((_c, memberId) =>
      Promise.resolve(memberId === "u2" ? withCheckIns(ton) : november(mind)),
    );
    renderWithProviders(<ClubToday clubId="c" />);
    const box = await screen.findByRole("list", { name: "ความคืบหน้าสัปดาห์นี้ของสมาชิก" });
    const user = userEvent.setup();
    await user.click(within(box).getByRole("button", { name: /ต้น/u }));
    const dialog = await screen.findByRole("dialog", { name: "📅 ปฏิทินของต้น" });
    await within(dialog).findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    return { dialog, user };
  }

  it("opens a friend's day with a message and photo as a popup over their calendar", async () => {
    const { dialog, user } = await openFriend();
    const day = within(dialog).getByRole("button", { name: "อ. 24 พ.ย. 2569 Check-in แล้ว" });
    await user.click(day);
    const popup = await screen.findByRole("dialog", { name: "อ. 24 พ.ย. 2569" });
    expect(popup.textContent).toContain("✅ Check-in เมื่อ 07:10 น.");
    expect(popup.textContent).toContain("“วิ่ง 5 กม. 🏃”");
    expect(popup.textContent).toContain("แก้ไขแล้ว");
    const photo = within(popup).getByRole("img", { name: "รูป Check-in ของต้น อ. 24 พ.ย. 2569" });
    expect(photo.getAttribute("src")).toContain("ci-2026-11-24");
    // The box under the calendar doesn't grow with it.
    expect(within(dialog).queryByRole("group", { name: /รายละเอียด/u })).toBeNull();

    fireEvent.error(photo);
    expect(
      within(popup).getByRole("img", {
        name: "รูป Check-in ของต้น อ. 24 พ.ย. 2569 (โหลดรูปไม่ได้)",
      }),
    ).toBeTruthy();

    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog", { name: "อ. 24 พ.ย. 2569" })).toBeNull();
    expect(screen.getByRole("dialog", { name: "📅 ปฏิทินของต้น" })).toBeTruthy();
    expect(document.activeElement).toBe(day);
  });

  it("opens a backdated day with a message as a popup too", async () => {
    const { dialog, user } = await openFriend();
    await user.click(
      within(dialog).getByRole("button", { name: "จ. 23 พ.ย. 2569 Check-in ย้อนหลัง" }),
    );
    const popup = await screen.findByRole("dialog", { name: "จ. 23 พ.ย. 2569" });
    expect(popup.textContent).toContain("“ลืมกดเมื่อวาน”");
    expect(popup.textContent).not.toContain("แก้ไขแล้ว");
    expect(within(popup).queryByRole("img")).toBeNull();

    await user.click(within(popup).getByRole("button", { name: "ปิด" }));
    expect(screen.queryByRole("dialog", { name: "จ. 23 พ.ย. 2569" })).toBeNull();
    expect(screen.getByRole("dialog", { name: "📅 ปฏิทินของต้น" })).toBeTruthy();
  });

  it("keeps the small box for a check-in with no message or photo", async () => {
    const { calendar } = await renderMyCalendar();
    const user = userEvent.setup();
    await user.click(within(calendar).getByRole("button", { name: "จ. 2 พ.ย. 2569 Check-in แล้ว" }));
    const detail = within(calendar).getByRole("group", { name: "รายละเอียด จ. 2 พ.ย. 2569" });
    expect(detail.textContent).toContain("✅ Check-in เมื่อ");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("offers ยกเลิก in the popup for my yesterday with a photo", async () => {
    const { calendar, onCancelCheckIn } = await renderMyCalendar(withCheckIns(mind));
    const user = userEvent.setup();
    await user.click(
      within(calendar).getByRole("button", { name: "อ. 24 พ.ย. 2569 Check-in แล้ว" }),
    );
    const popup = await screen.findByRole("dialog", { name: "อ. 24 พ.ย. 2569" });
    expect(
      within(popup).getByRole("img", { name: "รูป Check-in ของฉัน อ. 24 พ.ย. 2569" }),
    ).toBeTruthy();
    await user.click(within(popup).getByRole("button", { name: "ยกเลิก Check-in" }));
    expect(onCancelCheckIn).toHaveBeenCalledWith(
      expect.objectContaining({ id: "ci-2026-11-24" }),
      true,
    );
    expect(screen.queryByRole("dialog", { name: "อ. 24 พ.ย. 2569" })).toBeNull();
  });
});

describe("streak card", () => {
  it("shows my streak, my count this period and the club's longest", async () => {
    await renderMyCalendar();
    const card = section("🔥 Streak");
    expect(card.textContent).toContain("5 สัปดาห์");
    expect(card.textContent).toContain("ถึงเป้าติดกัน · ยาวสุด 7 สัปดาห์");
    expect(card.textContent).toContain("สัปดาห์นี้ของฉัน");
    expect(card.textContent).toContain("1 / 3 ครั้ง");
    expect(card.textContent).toContain("ยาวที่สุดใน Club");
    expect(card.textContent).toContain("แฟน · 9 สัปดาห์");
  });

  it("invites someone to start when nobody has a streak yet", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue({ ...progress, longestStreak: null });
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(november(mind));
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { name: "🔥 Streak" });
    expect(section("🔥 Streak").textContent).toContain("ยังไม่มีใครทำ Streak ได้ เริ่มเป็นคนแรกเลย!");
  });
});

describe("backdating from my calendar's yesterday ([C #63], US-6.2)", () => {
  /** Yesterday (the 24th) was not checked in. */
  const forgot = (who: MemberSummary) =>
    november(who, {
      days: november(who).days.map((d) =>
        d.date === "2026-11-24" ? { ...d, state: "missed", checkIn: null, overGoal: false } : d,
      ),
    });
  const BACKDATE = "✓ Check-in ย้อนหลัง";

  async function renderForgot(
    onOpen = vi.fn(),
    backdate: { date: string; onOpen: () => void } = {
      date: "2026-11-24",
      onOpen,
    },
  ) {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(forgot(mind));
    renderWithProviders(<ClubToday clubId="c" backdate={backdate} />);
    await screen.findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    return { calendar: section("📅 ปฏิทินของฉัน"), onOpen, user: userEvent.setup() };
  }

  it("offers the button in yesterday's small box and hands the day to the page", async () => {
    const { calendar, onOpen, user } = await renderForgot();
    expect(within(calendar).queryByRole("button", { name: BACKDATE })).toBeNull();

    await user.click(within(calendar).getByRole("button", { name: "อ. 24 พ.ย. 2569 ไม่ได้ทำ" }));
    const box = within(calendar).getByRole("group", { name: "รายละเอียด อ. 24 พ.ย. 2569" });
    expect(box.textContent).toContain("ไม่ได้ Check-in");
    await user.click(within(box).getByRole("button", { name: BACKDATE }));

    expect(onOpen).toHaveBeenCalledTimes(1);
    // The box makes room for the sheet the page opens.
    expect(within(calendar).queryByRole("group", { name: /รายละเอียด/u })).toBeNull();
  });

  it("is reachable with the keyboard", async () => {
    const { calendar, onOpen, user } = await renderForgot();
    within(calendar).getByRole("button", { name: "อ. 24 พ.ย. 2569 ไม่ได้ทำ" }).focus();
    await user.keyboard("{Enter}");
    // The box sits under the grid: Tab walks the days that follow, then reaches it.
    for (let i = 0; i < 10 && document.activeElement?.textContent !== BACKDATE; i++) {
      await user.tab();
    }
    expect(document.activeElement?.textContent).toBe(BACKDATE);
    await user.keyboard("{Enter}");
    expect(onOpen).toHaveBeenCalledTimes(1);
  });

  it("hints at yesterday's cell with a dashed outline, and only there", async () => {
    const { calendar } = await renderForgot();
    const outline = (name: string) =>
      within(calendar).getByRole("button", { name }).firstElementChild?.className ?? "";
    expect(outline("อ. 24 พ.ย. 2569 ไม่ได้ทำ")).toContain("border-dashed");
    expect(outline("ศ. 20 พ.ย. 2569 ไม่ได้ทำ")).not.toContain("border-dashed");
  });

  it("has no button on other days, even ones I missed", async () => {
    const { calendar, user } = await renderForgot();
    for (const name of ["ศ. 20 พ.ย. 2569 ไม่ได้ทำ", "พ. 25 พ.ย. 2569 วันนี้"]) {
      await user.click(within(calendar).getByRole("button", { name }));
      expect(within(calendar).getByRole("group", { name: /รายละเอียด/u })).toBeTruthy();
      expect(screen.queryByRole("button", { name: BACKDATE })).toBeNull();
    }
  });

  it("has no button and no hint when the page says backdating is not possible", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(forgot(mind));
    renderWithProviders(<ClubToday clubId="c" />);
    await screen.findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    const user = userEvent.setup();
    const cell = within(section("📅 ปฏิทินของฉัน")).getByRole("button", {
      name: "อ. 24 พ.ย. 2569 ไม่ได้ทำ",
    });
    expect(cell.firstElementChild?.className).not.toContain("border-dashed");
    await user.click(cell);
    expect(screen.queryByRole("button", { name: BACKDATE })).toBeNull();
  });

  it("has no button once yesterday has a check-in, and today's and yesterday's popups stay as they were", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(november(mind));
    renderWithProviders(
      <ClubToday clubId="c" backdate={{ date: "2026-11-24", onOpen: vi.fn() }} />,
    );
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "อ. 24 พ.ย. 2569 Check-in แล้ว" }));
    expect(screen.queryByRole("button", { name: BACKDATE })).toBeNull();
  });

  it("is not offered in a friend's calendar", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockImplementation((_c, memberId) =>
      Promise.resolve(memberId === "u2" ? forgot(ton) : november(mind)),
    );
    renderWithProviders(
      <ClubToday clubId="c" backdate={{ date: "2026-11-24", onOpen: vi.fn() }} />,
    );
    const box = await screen.findByRole("list", { name: "ความคืบหน้าสัปดาห์นี้ของสมาชิก" });
    const user = userEvent.setup();
    await user.click(within(box).getByRole("button", { name: /ต้น/u }));
    const dialog = await screen.findByRole("dialog", { name: "📅 ปฏิทินของต้น" });
    await within(dialog).findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    const cell = within(dialog).getByRole("button", { name: "อ. 24 พ.ย. 2569 ไม่ได้ทำ" });
    expect(cell.firstElementChild?.className).not.toContain("border-dashed");
    await user.click(cell);
    expect(within(dialog).queryByRole("button", { name: BACKDATE })).toBeNull();
  });
});

describe("checking in today from my calendar's today ([C #66], US-6.1 AC1.3.1)", () => {
  const CHECK_IN = "✓ Check-in วันนี้";
  const TODAY_CELL = "พ. 25 พ.ย. 2569 วันนี้";

  async function renderToday(history = november(mind), onCheckInToday = vi.fn()) {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(history);
    const view = renderWithProviders(<ClubToday clubId="c" onCheckInToday={onCheckInToday} />);
    await screen.findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    return {
      calendar: section("📅 ปฏิทินของฉัน"),
      onCheckInToday,
      user: userEvent.setup(),
      view,
    };
  }

  it("offers the button in today's small box and hands the request to the page", async () => {
    const { calendar, onCheckInToday, user } = await renderToday();
    expect(within(calendar).queryByRole("button", { name: CHECK_IN })).toBeNull();

    await user.click(within(calendar).getByRole("button", { name: TODAY_CELL }));
    const box = within(calendar).getByRole("group", { name: "รายละเอียด พ. 25 พ.ย. 2569" });
    expect(box.textContent).toContain("วันนี้ยังไม่ได้ Check-in");
    await user.click(within(box).getByRole("button", { name: CHECK_IN }));

    expect(onCheckInToday).toHaveBeenCalledTimes(1);
    // The box makes room for the sheet the page opens.
    expect(within(calendar).queryByRole("group", { name: /รายละเอียด/u })).toBeNull();
  });

  it("is reachable with the keyboard", async () => {
    const { calendar, onCheckInToday, user } = await renderToday();
    within(calendar).getByRole("button", { name: TODAY_CELL }).focus();
    await user.keyboard("{Enter}");
    for (let i = 0; i < 10 && document.activeElement?.textContent !== CHECK_IN; i++) {
      await user.tab();
    }
    expect(document.activeElement?.textContent).toBe(CHECK_IN);
    await user.keyboard("{Enter}");
    expect(onCheckInToday).toHaveBeenCalledTimes(1);
  });

  it("has no button on other days, even ones I missed or yesterday's backdate offer", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(november(mind));
    renderWithProviders(
      <ClubToday
        clubId="c"
        onCheckInToday={vi.fn()}
        backdate={{ date: "2026-11-24", onOpen: vi.fn() }}
      />,
    );
    const user = userEvent.setup();
    for (const name of ["ศ. 20 พ.ย. 2569 ไม่ได้ทำ", "อ. 24 พ.ย. 2569 Check-in แล้ว"]) {
      await user.click(await screen.findByRole("button", { name }));
      expect(screen.queryByRole("button", { name: CHECK_IN })).toBeNull();
    }
  });

  it("has no button when the page offers none", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(november(mind));
    renderWithProviders(<ClubToday clubId="c" />);
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: TODAY_CELL }));
    expect(screen.queryByRole("button", { name: CHECK_IN })).toBeNull();
  });

  it("leaves today's popup as it was once I have checked in", async () => {
    const today = checkIn("2026-11-25", "2026-11-25T00:10:00Z");
    const done = november(mind, {
      days: november(mind).days.map((d) =>
        d.date === "2026-11-25" ? { ...d, state: "today", checkIn: today } : d,
      ),
    });
    const { onCheckInToday, user } = await renderToday(done);
    await user.click(await screen.findByRole("button", { name: TODAY_CELL }));
    expect(screen.queryByRole("button", { name: CHECK_IN })).toBeNull();
    expect(onCheckInToday).not.toHaveBeenCalled();
  });

  it("takes the button away when midnight passes while the box is open (E19)", async () => {
    const { calendar, user, view } = await renderToday();
    await user.click(within(calendar).getByRole("button", { name: TODAY_CELL }));
    expect(within(calendar).getByRole("button", { name: CHECK_IN })).toBeTruthy();

    // The next load says it is the 26th: the chosen 25th is now yesterday.
    const next = november(mind, {
      today: "2026-11-26",
      days: november(mind).days.map((d) =>
        d.date === "2026-11-25"
          ? { ...d, state: "missed" as const }
          : d.date === "2026-11-26"
            ? { ...d, state: "today" as const }
            : d,
      ),
    });
    vi.mocked(progressApi.getMemberHistory).mockResolvedValue(next);
    await act(async () => {
      await view.client.invalidateQueries();
    });
    await waitFor(() => {
      expect(within(calendar).getByRole("button", { name: "พฤ. 26 พ.ย. 2569 วันนี้" })).toBeTruthy();
    });
    expect(within(calendar).queryByRole("button", { name: CHECK_IN })).toBeNull();
  });

  it("is not offered in a friend's calendar", async () => {
    vi.mocked(progressApi.getClubProgress).mockResolvedValue(progress);
    vi.mocked(progressApi.getMemberHistory).mockImplementation((_c, memberId) =>
      Promise.resolve(november(memberId === "u2" ? ton : mind)),
    );
    renderWithProviders(<ClubToday clubId="c" onCheckInToday={vi.fn()} />);
    const box = await screen.findByRole("list", { name: "ความคืบหน้าสัปดาห์นี้ของสมาชิก" });
    const user = userEvent.setup();
    await user.click(within(box).getByRole("button", { name: /ต้น/u }));
    const dialog = await screen.findByRole("dialog", { name: "📅 ปฏิทินของต้น" });
    await within(dialog).findByRole("heading", { level: 3, name: "พฤศจิกายน 2569" });
    await user.click(within(dialog).getByRole("button", { name: TODAY_CELL }));
    expect(within(dialog).queryByRole("button", { name: CHECK_IN })).toBeNull();
  });
});
