import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/button";
import { CheckInPhotoImage } from "@/components/check-in-photo-image";
import { Dialog } from "@/components/dialog";
import { cn } from "@/lib/utils";
import { formatThaiDate, formatThaiMonth, formatThaiTime, parseAppDate } from "@/lib/thai-date";
import { progressPercent } from "@/lib/progress";
import type { CheckIn } from "@/types/check-in";
import type { DayState, HistoryPeriod, MemberHistory } from "../api/progress-api";
import { addDays, addMonths, dayOfMonth, weekdayOf } from "../utils/calendar";
import { OVER_GOAL } from "../utils/over-goal";

/**
 * Yesterday can still be checked in ([C #63], US-6.2): the server's date and
 * what to do when the member asks for it. The page owns the sheet (it belongs
 * to the check-ins feature).
 */
export interface BackdateEntry {
  date: string;
  onOpen: () => void;
}

export interface HistoryCalendarProps {
  clubId: string;
  history: MemberHistory;
  /** Another month is loading: the grid stays and the arrows wait. */
  loadingMonth?: boolean;
  onMonthChange: (month: string) => void;
  /**
   * My own calendar only: today's check-in and yesterday's (normal or
   * backdated) get "ยกเลิก" in the day's popup while they can still be
   * cancelled (BR-C4, [C #42], [C #52]). Friends' calendars leave it out.
   */
  onCancelCheckIn?: (checkIn: CheckIn, yesterday: boolean) => void;
  /** My own calendar only: today's popup gets "✏️ แก้ข้อความ" ([C #52]). */
  onEditCheckIn?: (checkIn: CheckIn) => void;
  /** Bumped to open today's popup (the page's "✅ ทำแล้ว" chip, [C #52]). */
  openToday?: number;
  /**
   * My own calendar only: yesterday's box gets "✓ Check-in ย้อนหลัง" while the
   * server says it can be backdated ([C #63]). Left out when it cannot.
   */
  backdate?: BackdateEntry;
  /**
   * My own calendar only: today's box gets "✓ Check-in วันนี้" while I have not
   * checked in ([C #66]). The page opens the same sheet as the header button.
   */
  onCheckInToday?: () => void;
}

const WEEKDAYS = ["อา", "จ", "อ", "พ", "พฤ", "ศ", "ส"] as const;

/** Screen-reader words for each day (US-7.2 AC3). */
const STATE_LABEL: Record<DayState, string> = {
  checked_in: "Check-in แล้ว",
  backdated: "Check-in ย้อนหลัง",
  today: "วันนี้",
  not_member: "ยังไม่ได้เป็นสมาชิก",
  missed: "ไม่ได้ทำ",
  future: "ยังไม่ถึง",
};

const CELL: Record<DayState, string> = {
  checked_in: "border-2 border-apricot font-bold text-ink",
  backdated: "border-2 border-dashed border-apricot font-bold text-ink",
  today: "border-2 border-apricot bg-apricot font-extrabold text-ink-strong",
  not_member: "bg-subtle text-muted",
  missed: "border-2 border-line-soft text-muted",
  future: "text-muted",
};

/** What a tapped day says (Look D club-updates.dc.html B4). */
function dayDetail(state: DayState, checkIn: CheckIn | null, overGoal = false): string {
  const extra = checkIn && overGoal ? ` · ${OVER_GOAL}` : "";
  if (checkIn && (state === "checked_in" || state === "today")) {
    return `✅ Check-in เมื่อ ${formatThaiTime(new Date(checkIn.createdAt))}${extra}`;
  }
  switch (state) {
    case "backdated":
      return `↩ Check-in ย้อนหลัง${extra}`;
    case "today":
      return "⏳ วันนี้ยังไม่ได้ Check-in";
    case "not_member":
      return "➖ ยังไม่ได้เป็นสมาชิก";
    default:
      return "ไม่ได้ Check-in";
  }
}

/**
 * A member's month (US-7.2 AC3, Look D "📅 ปฏิทินของฉัน"): every day's state,
 * then the result of each goal period — chips per week, a bar for a monthly
 * goal. Moves between the member's first month and this month.
 */
export function HistoryCalendar({
  clubId,
  history,
  loadingMonth = false,
  onMonthChange,
  onCancelCheckIn,
  onEditCheckIn,
  openToday = 0,
  backdate,
  onCheckInToday,
}: HistoryCalendarProps) {
  const [selected, setSelected] = useState<string | null>(null);
  const { month, firstMonth, lastMonth, days } = history;
  const lead = days.length > 0 ? weekdayOf(days[0].date) : 0;
  const chosen = days.find((d) => d.date === selected) ?? null;
  const yesterday = addDays(history.today, -1);
  const mine = history.member.isMe;
  const canCancel =
    onCancelCheckIn !== undefined &&
    mine &&
    chosen?.checkIn != null &&
    (chosen.date === history.today || chosen.date === yesterday);
  // Yesterday, not checked in, on my calendar: the page's say-so is enough to offer it ([C #63]).
  const backdatable = (date: string) =>
    backdate !== undefined && mine && date === backdate.date && date === yesterday;
  const canBackdate =
    backdate !== undefined &&
    chosen !== null &&
    chosen.checkIn === null &&
    backdatable(chosen.date);
  // Today, not checked in, on my calendar ([C #66]). After midnight the chosen day is yesterday: no button.
  const canCheckInToday =
    onCheckInToday !== undefined &&
    mine &&
    chosen !== null &&
    chosen.checkIn === null &&
    chosen.date === history.today &&
    chosen.state === "today";
  const canEdit =
    onEditCheckIn !== undefined && mine && chosen?.checkIn != null && chosen.date === history.today;

  // The "✅ ทำแล้ว" chip asks for today's popup: go to this month, pick today.
  const { today } = history;
  // A remount (reload after an error) must not reopen an old request.
  const handled = useRef(openToday);
  useEffect(() => {
    if (openToday === handled.current) return;
    handled.current = openToday;
    setSelected(today);
    if (month !== lastMonth) onMonthChange(lastMonth);
    // Only a new request opens it, not a refetch: deps are just the request.
  }, [openToday]);

  // The month scrolls sideways on a phone: a new month starts at its first day.
  const scroller = useRef<HTMLDivElement>(null);
  const go = (n: number) => {
    setSelected(null);
    if (scroller.current) scroller.current.scrollLeft = 0;
    onMonthChange(addMonths(month, n));
  };

  return (
    <div className="flex flex-col gap-2.5" aria-busy={loadingMonth}>
      <div className="flex items-center justify-between gap-2">
        <button
          type="button"
          aria-label="เดือนก่อน"
          disabled={loadingMonth || month <= firstMonth}
          onClick={() => {
            go(-1);
          }}
          className="flex size-touch items-center justify-center rounded-full bg-subtle text-lg font-extrabold text-muted-strong hover:bg-line-soft disabled:opacity-40"
        >
          ‹
        </button>
        <h3 aria-live="polite" className="m-0 text-base font-bold">
          {formatThaiMonth(month)}
        </h3>
        <button
          type="button"
          aria-label="เดือนถัดไป"
          disabled={loadingMonth || month >= lastMonth}
          onClick={() => {
            go(1);
          }}
          className="flex size-touch items-center justify-center rounded-full bg-subtle text-lg font-extrabold text-muted-strong hover:bg-line-soft disabled:opacity-40"
        >
          ›
        </button>
      </div>

      {/* On a phone the month scrolls sideways inside this box (PRD 7.2), so a day stays 44px wide. */}
      <div
        ref={scroller}
        data-calendar-scroll
        className="flex flex-col gap-2.5 max-md:overflow-x-auto"
      >
        <div
          aria-hidden="true"
          className="grid grid-cols-7 gap-x-0 text-center text-fine font-bold text-muted max-md:min-w-[308px] md:gap-x-1"
        >
          {WEEKDAYS.map((w) => (
            <span key={w}>{w}</span>
          ))}
        </div>
        <ul
          aria-label={`ปฏิทิน ${formatThaiMonth(month)}`}
          className="m-0 grid list-none grid-cols-7 gap-x-0 gap-y-1 p-0 max-md:min-w-[308px] md:gap-x-1"
        >
          {Array.from({ length: lead }, (_, i) => (
            <li key={`lead-${String(i)}`} aria-hidden="true" />
          ))}
          {days.map((d) => {
            const label = `${formatThaiDate(parseAppDate(d.date))} ${STATE_LABEL[d.state]}`;
            const isSelected = d.date === selected;
            // A dashed grey ring on yesterday while it can still be backdated ([C #63]).
            const hint = d.state === "missed" && d.checkIn === null && backdatable(d.date);
            const circle = cn(
              "flex aspect-square w-full max-w-9 items-center justify-center rounded-full text-note",
              isSelected
                ? "border-2 border-brand bg-brand-soft font-extrabold text-brand-deep"
                : hint
                  ? "border-2 border-dashed border-muted font-bold text-ink"
                  : CELL[d.state],
            );
            return (
              <li key={d.date} className="flex justify-center">
                {d.state === "future" ? (
                  <span className="flex h-11 w-full items-center justify-center">
                    <span aria-hidden="true" className={circle}>
                      {dayOfMonth(d.date)}
                    </span>
                    <span className="sr-only">{label}</span>
                  </span>
                ) : (
                  <button
                    type="button"
                    data-date={d.date}
                    aria-label={label}
                    aria-pressed={isSelected}
                    onClick={() => {
                      setSelected(isSelected ? null : d.date);
                    }}
                    className="flex h-11 w-full items-center justify-center rounded-xl focus-visible:outline-2 focus-visible:outline-ink"
                  >
                    <span className={circle}>{dayOfMonth(d.date)}</span>
                  </button>
                )}
              </li>
            );
          })}
        </ul>
      </div>

      {chosen?.checkIn && (hasContent(chosen.checkIn) || canCancel || canEdit) ? (
        <DayPopup
          clubId={clubId}
          date={chosen.date}
          state={chosen.state}
          checkIn={chosen.checkIn}
          overGoal={chosen.overGoal}
          owner={history.member.isMe ? "ฉัน" : history.member.displayName}
          onCancel={
            canCancel
              ? (checkIn) => {
                  setSelected(null);
                  onCancelCheckIn(checkIn, checkIn.date !== history.today);
                }
              : undefined
          }
          onEdit={
            canEdit
              ? (checkIn) => {
                  setSelected(null);
                  onEditCheckIn(checkIn);
                }
              : undefined
          }
          onClose={() => {
            setSelected(null);
          }}
        />
      ) : chosen ? (
        <div
          role="group"
          aria-label={`รายละเอียด ${formatThaiDate(parseAppDate(chosen.date))}`}
          className="flex flex-wrap items-center gap-2.5 rounded-input border border-line-soft bg-card px-3 py-2.5 shadow-pop"
        >
          <div role="status" className="flex min-w-0 flex-[1_1_140px] flex-col">
            <b className="text-note">{formatThaiDate(parseAppDate(chosen.date))}</b>
            <span className="text-xs text-muted-strong">
              {dayDetail(chosen.state, chosen.checkIn, chosen.overGoal)}
            </span>
          </div>
          {canBackdate ? (
            <Button
              size="sm"
              onClick={() => {
                setSelected(null);
                backdate.onOpen();
              }}
            >
              ✓ Check-in ย้อนหลัง
            </Button>
          ) : null}
          {canCheckInToday ? (
            <Button
              size="sm"
              onClick={() => {
                setSelected(null);
                onCheckInToday();
              }}
            >
              ✓ Check-in วันนี้
            </Button>
          ) : null}
        </div>
      ) : null}

      <Legend />
      <PeriodResults periods={history.periods} month={month} lead={lead} />
    </div>
  );
}

/** A check-in worth a popup: it has words or a photo ([C #51]). */
function hasContent(checkIn: CheckIn | null): checkIn is CheckIn {
  return checkIn !== null && (checkIn.message !== null || checkIn.hasPhoto);
}

/**
 * A tapped day with a message or photo ([C #50], [C #51]): a popup instead of
 * a box that grows under the calendar. It can sit over a friend's calendar
 * modal; Escape closes only this one.
 */
function DayPopup({
  clubId,
  date,
  state,
  checkIn,
  overGoal,
  owner,
  onCancel,
  onEdit,
  onClose,
}: {
  clubId: string;
  date: string;
  state: DayState;
  checkIn: CheckIn;
  overGoal: boolean;
  /** "ฉัน" or the friend's name, for the photo's alt text. */
  owner: string;
  /** My today or yesterday ([C #42], [C #52]). */
  onCancel?: (checkIn: CheckIn) => void;
  /** My today ([C #52]). */
  onEdit?: (checkIn: CheckIn) => void;
  onClose: () => void;
}) {
  const day = formatThaiDate(parseAppDate(date));
  return (
    <Dialog
      title={day}
      description={dayDetail(state, checkIn, overGoal)}
      onClose={onClose}
      closeOnBackdrop
    >
      {/* Focus lands here, not on ยกเลิก, so a stray Enter doesn't start a cancel. */}
      <div data-autofocus tabIndex={-1} className="flex flex-col gap-3 outline-none">
        {checkIn.message ? (
          <p className="m-0 break-words whitespace-pre-line text-ink-strong">
            “{checkIn.message}”
            {checkIn.editedAt ? <span className="text-xs text-muted"> · แก้ไขแล้ว</span> : null}
          </p>
        ) : null}
        {checkIn.hasPhoto ? (
          <CheckInPhotoImage
            clubId={clubId}
            checkInId={checkIn.id}
            alt={`รูป Check-in ของ${owner} ${day}`}
            fallback="โหลดรูปไม่ได้"
            className="max-h-[60dvh] min-h-40 w-full rounded-input bg-subtle object-contain"
          />
        ) : null}
      </div>
      {onEdit || onCancel ? (
        <div className="flex flex-wrap gap-2">
          {onEdit ? (
            <button
              type="button"
              onClick={() => {
                onEdit(checkIn);
              }}
              className="min-h-touch rounded-full bg-subtle px-4 text-sm font-bold text-ink hover:bg-line-soft"
            >
              ✏️ แก้ข้อความ
            </button>
          ) : null}
          {onCancel ? (
            <button
              type="button"
              onClick={() => {
                onCancel(checkIn);
              }}
              className="min-h-touch rounded-full bg-danger-soft px-4 text-sm font-bold text-danger-ink hover:bg-danger-soft/70"
            >
              ยกเลิก Check-in
            </button>
          ) : null}
        </div>
      ) : null}
    </Dialog>
  );
}

function Legend() {
  const dot = "inline-block size-[18px] shrink-0 rounded-full";
  return (
    <ul className="m-0 flex list-none flex-wrap gap-x-3.5 gap-y-1.5 p-0 text-xs text-muted-strong">
      <li className="inline-flex items-center gap-1.5">
        <span aria-hidden="true" className={cn(dot, "border-2 border-apricot")} />
        Check-in
      </li>
      <li className="inline-flex items-center gap-1.5">
        <span aria-hidden="true" className={cn(dot, "border-2 border-dashed border-apricot")} />
        ย้อนหลัง
      </li>
      <li className="inline-flex items-center gap-1.5">
        <span aria-hidden="true" className={cn(dot, "bg-apricot")} />
        วันนี้
      </li>
      <li className="inline-flex items-center gap-1.5">
        <span aria-hidden="true" className={cn(dot, "border-2 border-line-soft")} />
        ไม่ได้ทำ
      </li>
      <li className="inline-flex items-center gap-1.5">
        <span aria-hidden="true" className={cn(dot, "bg-subtle")} />
        ยังไม่ได้เป็นสมาชิก
      </li>
    </ul>
  );
}

function periodMark(p: HistoryPeriod): { emoji: string; word: string; tone: string } {
  if (p.reached) return { emoji: "✅", word: "ถึงเป้า", tone: "bg-success-soft text-success-ink" };
  if (p.status === "active")
    return { emoji: "⏳", word: "กำลังดำเนินอยู่", tone: "bg-sun text-warn-ink" };
  if (p.status === "closing")
    return { emoji: "⏳", word: "รอปิดรอบ ย้อนหลังได้ถึงเที่ยงคืนนี้", tone: "bg-sun text-warn-ink" };
  return { emoji: "❌", word: "ไม่ถึงเป้า", tone: "bg-danger-soft text-danger-ink" };
}

function range(p: HistoryPeriod): string {
  return `${formatThaiDate(parseAppDate(p.start))} – ${formatThaiDate(parseAppDate(p.end))}`;
}

/**
 * The calendar row (1-based) a week sits on in this month, so the numbers
 * match the grid even when a week has no result (a gap between leaving and
 * rejoining). A week that began last month is week 1.
 */
function weekRow(p: HistoryPeriod, month: string, lead: number): number {
  const first = `${month}-01`;
  const day = p.start < first ? 1 : dayOfMonth(p.start);
  return Math.floor((lead + day - 1) / 7) + 1;
}

/**
 * Per-period results (US-7.2 AC3): a chip per week for a weekly goal, a bar
 * for a monthly goal. A daily goal's periods are the days themselves.
 */
function PeriodResults({
  periods,
  month,
  lead,
}: {
  periods: HistoryPeriod[];
  month: string;
  /** Blank cells before the 1st (its weekday). */
  lead: number;
}) {
  const weeks = periods.filter((p) => p.goalType === "weekly");
  const months = periods.filter((p) => p.goalType === "monthly");
  if (weeks.length === 0 && months.length === 0) return null;
  return (
    <div className="flex flex-col gap-2">
      {weeks.length > 0 ? (
        <ul
          aria-label="ผลรายสัปดาห์"
          className="m-0 flex list-none flex-wrap gap-1.5 p-0 text-xs font-bold"
        >
          {weeks.map((p) => {
            const mark = periodMark(p);
            const name =
              p.status === "active" ? "สัปดาห์นี้" : `สัปดาห์ ${String(weekRow(p, month, lead))}`;
            return (
              <li key={p.start} className={cn("rounded-full px-2.5 py-[3px]", mark.tone)}>
                <span aria-hidden="true">
                  {name} {mark.emoji} {p.count}/{p.target}
                </span>
                <span className="sr-only">
                  {`${name} (${range(p)}) ${mark.word} ${String(p.count)}/${String(p.target)} ครั้ง`}
                </span>
              </li>
            );
          })}
        </ul>
      ) : null}
      {months.map((p) => {
        const mark = periodMark(p);
        const name = p.status === "active" ? "เดือนนี้" : "ทั้งเดือน";
        return (
          <div key={p.start} className="flex flex-col gap-1.5">
            <span className="sr-only">
              {`${name} (${range(p)}) ${mark.word} ${String(p.count)}/${String(p.target)} ครั้ง`}
            </span>
            <div aria-hidden="true" className="flex justify-between text-xs font-bold">
              <span>
                {name} {mark.emoji}
              </span>
              <span>
                {p.count}/{p.target} ครั้ง
              </span>
            </div>
            <div aria-hidden="true" className="h-2 overflow-hidden rounded-full bg-line-soft">
              <div
                className={cn("h-2 rounded-full", p.reached ? "bg-success" : "bg-brand")}
                style={{ width: `${String(progressPercent(p.count, p.target))}%` }}
              />
            </div>
          </div>
        );
      })}
    </div>
  );
}
