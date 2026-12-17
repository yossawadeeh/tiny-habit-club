import { api } from "@/service/api";
import type { ItemEnvelope } from "@/service/envelope";
import type { CheckIn } from "@/types/check-in";
import type { GoalType, PeriodProgress } from "@/types/progress";

export interface MemberSummary {
  id: string;
  displayName: string;
  avatarUrl: string | null;
  isMe: boolean;
}

export interface ClubProgress {
  /** The server's today, "YYYY-MM-DD" (BR-T). */
  today: string;
  goal: { type: GoalType; target: number; effectiveFrom: string };
  /** Last day of the current period. */
  periodEnd: string;
  /** Days left in the period, today included ([C #33]). */
  daysLeft: number;
  memberCount: number;
  reachedCount: number;
  /**
   * In check-in order, each with today's check-in. overGoal: it came after this
   * period's goal was reached, shown as "เกินเป้า ✨" (US-6.1 AC3).
   */
  checkedIn: { member: MemberSummary; checkIn: CheckIn; overGoal: boolean }[];
  /** By name. */
  notCheckedIn: MemberSummary[];
  /** Most check-ins still missing first, then by name ([C #33]). */
  members: { member: MemberSummary; progress: PeriodProgress }[];
  /** "Streak ยาวที่สุดใน Club" (US-7.2 AC5); null while nobody has a streak ([C #34]). */
  longestStreak: { member: MemberSummary; longest: number; goalType: GoalType } | null;
}

export async function getClubProgress(clubId: string): Promise<ClubProgress> {
  const res = await api.get<ItemEnvelope<ClubProgress>>(
    `/clubs/${encodeURIComponent(clubId)}/progress`,
  );
  return res.data.data.item;
}

/**
 * A calendar day (US-7.2 AC3): ✅ checked_in, ↩ backdated, ⏳ today,
 * ➖ not_member (before the club, before joining or between leaving and
 * rejoining), missed, future.
 */
export type DayState = "checked_in" | "backdated" | "today" | "not_member" | "missed" | "future";

/** BR-G3: active = in progress, closing = over but its last day can still be backdated today. */
export type PeriodStatus = "active" | "closing" | "met" | "missed";

export interface HistoryPeriod {
  goalType: GoalType;
  start: string;
  end: string;
  count: number;
  /** Prorated in a partial period (BR-G5). */
  target: number;
  partial: boolean;
  reached: boolean;
  status: PeriodStatus;
}

export interface MemberHistory {
  member: MemberSummary;
  /** The server's today (BR-T). */
  today: string;
  /** "YYYY-MM" shown. */
  month: string;
  /** The calendar moves between firstMonth and lastMonth (this month). */
  firstMonth: string;
  lastMonth: string;
  /** overGoal: the day's check-in came after its period's goal was reached (US-6.1 AC3). */
  days: { date: string; state: DayState; checkIn: CheckIn | null; overGoal: boolean }[];
  /** Goal periods overlapping the month, each judged by its own goal (AC3.1). */
  periods: HistoryPeriod[];
  /** Since the latest join (E13). */
  streak: { current: number; longest: number; goalType: GoalType };
}

/** A current member's month; without `month` the server picks this month. */
export async function getMemberHistory(
  clubId: string,
  memberId: string,
  month?: string,
): Promise<MemberHistory> {
  const res = await api.get<ItemEnvelope<MemberHistory>>(
    `/clubs/${encodeURIComponent(clubId)}/members/${encodeURIComponent(memberId)}/history`,
    { params: month ? { month } : undefined },
  );
  return res.data.data.item;
}
