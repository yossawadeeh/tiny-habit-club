import type { GoalType } from "@/types/progress";

const UNIT: Record<GoalType, string> = { daily: "วัน", weekly: "สัปดาห์", monthly: "เดือน" };

const ICON: Record<GoalType, string> = { daily: "☀️", weekly: "📆", monthly: "🗓️" };

/** "ทุกวัน", "อย่างน้อย 3 ครั้ง/สัปดาห์", "อย่างน้อย 8 ครั้ง/เดือน" (US-3.1 AC3). */
export function goalLabel(goal: { type: GoalType; target: number }): string {
  if (goal.type === "daily") return "ทุกวัน";
  return `อย่างน้อย ${String(goal.target)} ครั้ง/${UNIT[goal.type]}`;
}

/** "☀️ ทุกวัน" — label with the goal type's icon (PRD 6.2 pending-goal bar, Activity). */
export function goalLabelWithIcon(goal: { type: GoalType; target: number }): string {
  return `${ICON[goal.type]} ${goalLabel(goal)}`;
}
