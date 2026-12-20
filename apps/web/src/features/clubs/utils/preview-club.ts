import type { GoalType } from "@/types/progress";
import type { Club } from "../api/clubs-api";
import { DEFAULT_CLUB_EMOJI } from "./club-emojis";
import { clampTarget } from "./goal";

export interface PreviewClubInput {
  emoji: string;
  name: string;
  goalType: GoalType;
  goalTarget: number;
}

/** The name the preview shows until one is typed. */
export const PREVIEW_NAME = "ชื่อ Club";

/** Days left in a fresh period, only used if the card ever shows its "at risk" chip. */
const DAYS_LEFT: Record<GoalType, number> = { daily: 1, weekly: 7, monthly: 30 };

/**
 * The club the user is about to create, as the Home card would show it right after:
 * the owner, the only member, nothing checked in yet this period ([C #73]).
 * The card shows no dates, so the date fields are left empty (no client clock, BR-T).
 */
export function buildPreviewClub({ emoji, name, goalType, goalTarget }: PreviewClubInput): Club {
  const target = clampTarget(goalType, goalTarget);
  return {
    id: "preview",
    name: name.trim() || PREVIEW_NAME,
    description: null,
    emoji: emoji || DEFAULT_CLUB_EMOJI,
    role: "owner",
    memberCount: 1,
    maxMembers: 30,
    startDate: "",
    goal: { type: goalType, target, effectiveFrom: "" },
    pendingGoal: null,
    inviteToken: "",
    today: "",
    myCheckIn: null,
    checkedInCount: 0,
    myProgress: {
      goalType,
      count: 0,
      target,
      missing: target,
      daysLeft: DAYS_LEFT[goalType],
      reached: false,
      badge: "not_started",
      checkedInToday: false,
      streak: { current: 0, longest: 0, goalType },
    },
  };
}
