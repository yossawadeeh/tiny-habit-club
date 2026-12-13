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
  /** In check-in order, each with today's check-in. */
  checkedIn: { member: MemberSummary; checkIn: CheckIn }[];
  /** By name. */
  notCheckedIn: MemberSummary[];
  /** Most check-ins still missing first, then by name ([C #33]). */
  members: { member: MemberSummary; progress: PeriodProgress }[];
}

export async function getClubProgress(clubId: string): Promise<ClubProgress> {
  const res = await api.get<ItemEnvelope<ClubProgress>>(
    `/clubs/${encodeURIComponent(clubId)}/progress`,
  );
  return res.data.data.item;
}
