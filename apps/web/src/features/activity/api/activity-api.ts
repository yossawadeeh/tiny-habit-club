import { api } from "@/service/api";
import type { ItemEnvelope } from "@/service/envelope";
import type { CheckIn } from "@/types/check-in";
import type { GoalType } from "@/types/progress";

/** Who did it, with their current name and picture (US-5.1 AC4). */
export interface ActivityActor {
  id: string;
  displayName: string;
  avatarUrl: string | null;
  isMe: boolean;
  /** No longer a member: shown with "ออกจาก Club แล้ว". */
  hasLeft: boolean;
}

/** Item types of the club's own events (task 022); "checkin" is the other kind. */
export type ActivityEventType =
  | "member_joined"
  | "member_left"
  | "member_removed"
  | "club_updated"
  | "goal_pending"
  | "goal_canceled";

/** The goal a goal item is about as it was set. effectiveFrom (YYYY-MM-DD, goal_pending only) is when it starts. */
export interface ActivityGoal {
  type: GoalType;
  target: number;
  effectiveFrom: string | null;
}

/**
 * One item of the club's feed (US-9.1). `id` orders the feed (larger = newer).
 * For type "checkin", checkIn is the check-in as it is now (latest message,
 * editedAt, isBackdated, hasPhoto). Member items (member_joined, member_left,
 * member_removed) are about `actor`, the member who joined, left or was
 * removed. club_updated: the owner (`actor`) changed `changedFields` (name,
 * description, emoji). goal_pending / goal_canceled carry `goal`. Other types
 * (reactions, task 023) may arrive: unknown ones are not shown.
 */
export interface Activity {
  id: string;
  type: string;
  createdAt: string;
  actor: ActivityActor;
  checkIn: CheckIn | null;
  changedFields: string[];
  goal: ActivityGoal | null;
}

/** A page of 30, newest first; nextBefore is the cursor of the older page (null = none). */
export interface ActivityPage {
  items: Activity[];
  nextBefore: string | null;
}

export async function getActivities(
  clubId: string,
  before?: string,
  signal?: AbortSignal,
): Promise<ActivityPage> {
  const res = await api.get<ItemEnvelope<ActivityPage>>(
    `/clubs/${encodeURIComponent(clubId)}/activities`,
    { params: before ? { before } : undefined, signal },
  );
  return res.data.data.item;
}

/** One item as it is now; ACTIVITY_NOT_FOUND once it is gone (a cancelled check-in). */
export async function getActivity(clubId: string, activityId: string): Promise<Activity> {
  const res = await api.get<ItemEnvelope<Activity>>(
    `/clubs/${encodeURIComponent(clubId)}/activities/${encodeURIComponent(activityId)}`,
  );
  return res.data.data.item;
}
