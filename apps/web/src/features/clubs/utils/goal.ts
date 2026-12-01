export type GoalType = "daily" | "weekly" | "monthly";

export interface Goal {
  type: GoalType;
  target: number;
  effectiveFrom: string; // YYYY-MM-DD, server timezone
}

/** Allowed target range per goal type (BR-G1). */
export const GOAL_RANGE: Record<GoalType, { min: number; max: number }> = {
  daily: { min: 1, max: 1 },
  weekly: { min: 1, max: 7 },
  monthly: { min: 1, max: 28 },
};

const UNIT: Record<GoalType, string> = { daily: "วัน", weekly: "สัปดาห์", monthly: "เดือน" };

const ICON: Record<GoalType, string> = { daily: "☀️", weekly: "📆", monthly: "🗓️" };

/** "☀️ ทุกวัน" — label with the goal type's icon (PRD 6.2 pending-goal bar). */
export function goalLabelWithIcon(goal: Pick<Goal, "type" | "target">): string {
  return `${ICON[goal.type]} ${goalLabel(goal)}`;
}

/** "ทุกวัน", "อย่างน้อย 3 ครั้ง/สัปดาห์", "อย่างน้อย 8 ครั้ง/เดือน" (US-3.1 AC3). */
export function goalLabel(goal: Pick<Goal, "type" | "target">): string {
  if (goal.type === "daily") return "ทุกวัน";
  return `อย่างน้อย ${String(goal.target)} ครั้ง/${UNIT[goal.type]}`;
}

/** Streak unit (US-3.3 AC1): วัน / สัปดาห์ / เดือน */
export function periodUnit(type: GoalType): string {
  return UNIT[type];
}

/** Keeps a target inside the range of its goal type. */
export function clampTarget(type: GoalType, target: number): number {
  const { min, max } = GOAL_RANGE[type];
  return Math.min(max, Math.max(min, target));
}
