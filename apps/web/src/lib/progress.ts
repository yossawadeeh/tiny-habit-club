import type { GoalType, ProgressBadge } from "@/types/progress";

const UNIT: Record<GoalType, string> = { daily: "วัน", weekly: "สัปดาห์", monthly: "เดือน" };
const THIS_PERIOD: Record<GoalType, string> = {
  daily: "วันนี้",
  weekly: "สัปดาห์นี้",
  monthly: "เดือนนี้",
};

/** Streak unit (US-3.3 AC1, US-7.2 AC1): วัน / สัปดาห์ / เดือน */
export function periodUnit(type: GoalType): string {
  return UNIT[type];
}

/** "วันนี้" / "สัปดาห์นี้" / "เดือนนี้" — the current period's name (US-7.1 AC2). */
export function thisPeriod(type: GoalType): string {
  return THIS_PERIOD[type];
}

/** BR-G4 badges: the emoji the mockups show and the words a screen reader reads. */
export const BADGES: Record<Exclude<ProgressBadge, "">, { emoji: string; label: string }> = {
  reached: { emoji: "🎉", label: "ถึงเป้าแล้ว" },
  at_risk: { emoji: "⚠️", label: "เสี่ยงไม่ถึงเป้า" },
  failed: { emoji: "❌", label: "ไม่ถึงเป้ารอบนี้แล้ว" },
  not_started: { emoji: "👀", label: "ยังไม่เริ่ม" },
};

/** Progress bar width, 0–100 (a member can go past the target). */
export function progressPercent(count: number, target: number): number {
  if (target <= 0) return 100;
  return Math.min(100, Math.round((count / target) * 100));
}
