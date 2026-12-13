/** Goal period type (BR-G1); shared by clubs (goal) and progress. */
export type GoalType = "daily" | "weekly" | "monthly";

/** BR-G4 badge: 🎉 reached, ⚠️ at risk, ❌ can no longer reach, 👀 not started, "" none. */
export type ProgressBadge = "reached" | "at_risk" | "failed" | "not_started" | "";

/** One member's progress in the current period, as the API computes it (F7). */
export interface PeriodProgress {
  goalType: GoalType;
  count: number;
  /** Prorated in a partial period (BR-G5). */
  target: number;
  missing: number;
  /** Days left in the period, today included ([C #33]). */
  daysLeft: number;
  reached: boolean;
  badge: ProgressBadge;
  checkedInToday: boolean;
  /** Since the latest join; longest is in the same unit (US-7.2 AC1–AC2). */
  streak: { current: number; longest: number; goalType: GoalType };
}
