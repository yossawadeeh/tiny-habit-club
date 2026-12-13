/**
 * Calendar arithmetic on the API's plain dates ("YYYY-MM-DD", "YYYY-MM"),
 * done in UTC so the device's timezone never shifts a day (BR-T).
 */

function utc(day: string): Date {
  const [y, m, d] = day.split("-").map(Number);
  return new Date(Date.UTC(y, m - 1, d));
}

function ymd(date: Date): string {
  return date.toISOString().slice(0, 10);
}

/** "2026-11-25", -1 → "2026-11-24" */
export function addDays(day: string, n: number): string {
  const date = utc(day);
  date.setUTCDate(date.getUTCDate() + n);
  return ymd(date);
}

/** "2026-01", -1 → "2025-12" */
export function addMonths(month: string, n: number): string {
  const date = utc(`${month}-01`);
  date.setUTCMonth(date.getUTCMonth() + n);
  return ymd(date).slice(0, 7);
}

/** 0 = Sunday … 6 = Saturday; weeks run Sunday–Saturday ([C #24]). */
export function weekdayOf(day: string): number {
  return utc(day).getUTCDay();
}

/** Day of the month, "2026-11-05" → 5. */
export function dayOfMonth(day: string): number {
  return Number(day.slice(8, 10));
}
