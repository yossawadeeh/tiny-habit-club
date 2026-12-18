/**
 * Thai date/time formatting per PRD Section 7.3, always in the server timezone
 * (Asia/Bangkok, BR-T) regardless of the viewer's device timezone.
 *   formatThaiDate → "พ. 25 พ.ย. 2569"
 *   formatThaiTime → "06:58 น."
 */
export const APP_TIME_ZONE = "Asia/Bangkok";

const WEEKDAYS = ["อา.", "จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส."] as const;
const MONTHS = [
  "ม.ค.",
  "ก.พ.",
  "มี.ค.",
  "เม.ย.",
  "พ.ค.",
  "มิ.ย.",
  "ก.ค.",
  "ส.ค.",
  "ก.ย.",
  "ต.ค.",
  "พ.ย.",
  "ธ.ค.",
] as const;

const BUDDHIST_ERA_OFFSET = 543;

interface ZonedParts {
  year: number;
  month: number; // 1-12
  day: number;
  weekday: number; // 0 = Sunday
  hour: number;
  minute: number;
}

const partsFormatter = new Intl.DateTimeFormat("en-US", {
  timeZone: APP_TIME_ZONE,
  year: "numeric",
  month: "numeric",
  day: "numeric",
  hour: "numeric",
  minute: "numeric",
  hourCycle: "h23",
  weekday: "short",
});

const WEEKDAY_INDEX: Record<string, number> = {
  Sun: 0,
  Mon: 1,
  Tue: 2,
  Wed: 3,
  Thu: 4,
  Fri: 5,
  Sat: 6,
};

function zonedParts(date: Date): ZonedParts {
  const get = (type: Intl.DateTimeFormatPartTypes): string =>
    partsFormatter.formatToParts(date).find((p) => p.type === type)?.value ?? "";
  return {
    year: Number(get("year")),
    month: Number(get("month")),
    day: Number(get("day")),
    weekday: WEEKDAY_INDEX[get("weekday")] ?? 0,
    hour: Number(get("hour")),
    minute: Number(get("minute")),
  };
}

/** "พ. 25 พ.ย. 2569" */
export function formatThaiDate(date: Date): string {
  const p = zonedParts(date);
  return `${WEEKDAYS[p.weekday]} ${String(p.day)} ${MONTHS[p.month - 1]} ${String(p.year + BUDDHIST_ERA_OFFSET)}`;
}

/** The calendar day of date in Bangkok, "YYYY-MM-DD" (to compare with the server's today, BR-T). */
export function appDayOf(date: Date): string {
  const p = zonedParts(date);
  return `${String(p.year)}-${String(p.month).padStart(2, "0")}-${String(p.day).padStart(2, "0")}`;
}

/** "06:58 น." */
export function formatThaiTime(date: Date): string {
  const p = zonedParts(date);
  return `${String(p.hour).padStart(2, "0")}:${String(p.minute).padStart(2, "0")} น.`;
}

const WEEKDAY_NAMES = ["อาทิตย์", "จันทร์", "อังคาร", "พุธ", "พฤหัสบดี", "ศุกร์", "เสาร์"] as const;

/** Full Thai weekday name in Bangkok time, e.g. "พุธ" (Home greeting "สวัสดีวันพุธ"). */
export function thaiWeekdayName(date: Date): string {
  return WEEKDAY_NAMES[zonedParts(date).weekday];
}

/** Parses a calendar day "YYYY-MM-DD" from the API as that day in Bangkok. */
export function parseAppDate(day: string): Date {
  return new Date(`${day}T00:00:00+07:00`);
}

const MONTH_NAMES = [
  "มกราคม",
  "กุมภาพันธ์",
  "มีนาคม",
  "เมษายน",
  "พฤษภาคม",
  "มิถุนายน",
  "กรกฎาคม",
  "สิงหาคม",
  "กันยายน",
  "ตุลาคม",
  "พฤศจิกายน",
  "ธันวาคม",
] as const;

/** Calendar heading with the full month name (PRD 7.3): "2026-11" → "พฤศจิกายน 2569". */
export function formatThaiMonth(month: string): string {
  const [year, m] = month.split("-").map(Number);
  return `${MONTH_NAMES[m - 1]} ${String(year + BUDDHIST_ERA_OFFSET)}`;
}

const MINUTE_MS = 60_000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;

/**
 * Relative time for Activity and Chat (PRD 7.3): "เมื่อสักครู่" under a
 * minute, "5 นาทีที่แล้ว", "3 ชั่วโมงที่แล้ว", and from 24 hours on the date
 * ("อ. 24 พ.ย. 2569"). Only a display of elapsed time: "today" still comes
 * from the server (BR-T). A time slightly ahead of now (clock skew) reads
 * as "เมื่อสักครู่".
 */
export function formatRelativeThai(date: Date, now: Date): string {
  const elapsed = now.getTime() - date.getTime();
  if (elapsed < MINUTE_MS) return "เมื่อสักครู่";
  if (elapsed < HOUR_MS) return `${String(Math.floor(elapsed / MINUTE_MS))} นาทีที่แล้ว`;
  if (elapsed < DAY_MS) return `${String(Math.floor(elapsed / HOUR_MS))} ชั่วโมงที่แล้ว`;
  return formatThaiDate(date);
}

/**
 * When a member was last online (US-11.1 AC5), after "ออนไลน์ล่าสุด":
 * "เมื่อสักครู่" under a minute, "15 นาทีที่แล้ว", "2 ชั่วโมงที่แล้ว",
 * "3 วันที่แล้ว" up to 7 days, then the date ("พ. 18 พ.ย. 2569", PRD 7.3) in
 * Bangkok time. Unlike formatRelativeThai it keeps counting days for a week.
 */
export function formatLastSeenThai(date: Date, now: Date): string {
  const elapsed = now.getTime() - date.getTime();
  if (elapsed > 7 * DAY_MS) return formatThaiDate(date);
  if (elapsed >= DAY_MS) return `${String(Math.floor(elapsed / DAY_MS))} วันที่แล้ว`;
  return formatRelativeThai(date, now);
}
