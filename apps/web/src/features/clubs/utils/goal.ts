import type { GoalType } from "@/types/progress";
import { goalLabel, goalLabelWithIcon } from "@/lib/goal-label";
import { periodUnit } from "@/lib/progress";

export type { GoalType };
export { goalLabel, goalLabelWithIcon, periodUnit };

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

/** Keeps a target inside the range of its goal type. */
export function clampTarget(type: GoalType, target: number): number {
  const { min, max } = GOAL_RANGE[type];
  return Math.min(max, Math.max(min, target));
}
