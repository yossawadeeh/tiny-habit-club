import { useEffect, useRef, useState } from "react";
import { CheckInPhotoImage } from "@/components/check-in-photo-image";
import { Dialog } from "@/components/dialog";
import { cn } from "@/lib/utils";
import { formatThaiDate, formatThaiMonth, formatThaiTime, parseAppDate } from "@/lib/thai-date";
import { progressPercent } from "@/lib/progress";
import type { CheckIn } from "@/types/check-in";
import type { DayState, HistoryPeriod, MemberHistory } from "../api/progress-api";
import { addDays, addMonths, dayOfMonth, weekdayOf } from "../utils/calendar";

export interface HistoryCalendarProps {
  clubId: string;
  history: MemberHistory;
  /** Another month is loading: the grid stays and the arrows wait. */
  loadingMonth?: boolean;
  onMonthChange: (month: string) => void;
  /**
   * My own calendar only: yesterday's normal check-in gets "ยกเลิก" while it
   * can still be cancelled (BR-C4, [C #42]). Friends' calendars leave it out.
   */
  onCancelCheckIn?: (checkIn: CheckIn) => void;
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
function dayDetail(state: DayState, checkIn: CheckIn | null): string {
  if (checkIn && (state === "checked_in" || state === "today")) {
    return `✅ Check-in เมื่อ ${formatThaiTime(new Date(checkIn.createdAt))}`;
  }
  switch (state) {
    case "backdated":
      return "↩ Check-in ย้อนหลัง";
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
}: HistoryCalendarProps) {
  const [selected, setSelected] = useState<string | null>(null);
  const { month, firstMonth, lastMonth, days } = history;
  const lead = days.length > 0 ? weekdayOf(days[0].date) : 0;
  const chosen = days.find((d) => d.date === selected) ?? null;
  const yesterday = addDays(history.today, -1);
  const canCancel =
    onCancelCheckIn !== undefined &&
    history.member.isMe &&
    chosen?.date === yesterday &&
    chosen.state === "checked_in" &&
    chosen.checkIn !== null;

  // After a cancel the "ยกเลิก" button disappears with the refreshed data.
  // If it took focus with it, put focus back on the day it belonged to.
  const gridRef = useRef<HTMLUListElement>(null);
  const hadCancel = useRef(false);
  useEffect(() => {
    if (hadCancel.current && !canCancel && selected) {
      const active = document.activeElement;
      if (!active || active === document.body) {
        gridRef.current?.querySelector<HTMLElement>(`[data-date="${selected}"]`)?.focus();
      }
    }
    hadCancel.current = canCancel;
  }, [canCancel, selected]);

  const go = (n: number) => {
    setSelected(null);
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

      <div
        aria-hidden="true"
        className="grid grid-cols-7 gap-1 text-center text-[11px] font-bold text-muted"
      >
        {WEEKDAYS.map((w) => (
          <span key={w}>{w}</span>
        ))}
      </div>
      <ul
        ref={gridRef}
        aria-label={`ปฏิทิน ${formatThaiMonth(month)}`}
        className="m-0 grid list-none grid-cols-7 gap-1 p-0"
      >
        {Array.from({ length: lead }, (_, i) => (
          <li key={`lead-${String(i)}`} aria-hidden="true" />
        ))}
        {days.map((d) => {
          const label = `${formatThaiDate(parseAppDate(d.date))} ${STATE_LABEL[d.state]}`;
          const isSelected = d.date === selected;
          const circle = cn(
            "flex aspect-square w-full max-w-9 items-center justify-center rounded-full text-[13px]",
            isSelected
              ? "border-2 border-brand bg-brand-soft font-extrabold text-brand-deep"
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

      {chosen && hasContent(chosen.checkIn) ? (
        <DayPopup
          clubId={clubId}
          date={chosen.date}
          state={chosen.state}
          checkIn={chosen.checkIn}
          owner={history.member.isMe ? "ฉัน" : history.member.displayName}
          onCancel={
            canCancel
              ? (checkIn) => {
                  setSelected(null);
                  onCancelCheckIn(checkIn);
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
            <b className="text-[13px]">{formatThaiDate(parseAppDate(chosen.date))}</b>
            <span className="text-xs text-muted-strong">
              {dayDetail(chosen.state, chosen.checkIn)}
            </span>
          </div>
          {canCancel && chosen.checkIn ? (
            <button
              type="button"
              onClick={() => {
                if (chosen.checkIn) onCancelCheckIn(chosen.checkIn);
              }}
              className="min-h-touch rounded-full bg-danger-soft px-4 text-sm font-bold text-danger-ink hover:bg-danger-soft/70"
            >
              ยกเลิก
            </button>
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
  owner,
  onCancel,
  onClose,
}: {
  clubId: string;
  date: string;
  state: DayState;
  checkIn: CheckIn;
  /** "ฉัน" or the friend's name, for the photo's alt text. */
  owner: string;
  /** My yesterday only ([C #42]). */
  onCancel?: (checkIn: CheckIn) => void;
  onClose: () => void;
}) {
  const day = formatThaiDate(parseAppDate(date));
  return (
    <Dialog title={day} description={dayDetail(state, checkIn)} onClose={onClose} closeOnBackdrop>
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
      {onCancel ? (
        <button
          type="button"
          onClick={() => {
            onCancel(checkIn);
          }}
          className="min-h-touch self-start rounded-full bg-danger-soft px-4 text-sm font-bold text-danger-ink hover:bg-danger-soft/70"
        >
          ยกเลิก
        </button>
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
