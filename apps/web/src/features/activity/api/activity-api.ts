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

/** A member who gave a reaction, with their current name (US-8.1 AC6). */
export interface ReactionMember {
  id: string;
  displayName: string;
  isMe: boolean;
}

/** One emoji of a check-in: how many gave it and who, in the order they reacted. */
export interface ReactionGroup {
  emoji: string;
  count: number;
  members: ReactionMember[];
}

/** The reactions of a check-in as the caller sees them; myReaction is null without one. */
export interface ReactionSummary {
  reactions: ReactionGroup[];
  myReaction: string | null;
}

/** What a "reaction" item says: the actor gave `emoji` to the check-in of `owner` ("X กด 🔥 ให้ Check-in ของ Y"). */
export interface ActivityReaction {
  emoji: string;
  checkInId: string;
  owner: ReactionMember;
}

/** Item types of the club's own events (task 022); "checkin" and "reaction" are the others. */
export type ActivityEventType =
  | "member_joined"
  | "member_left"
  | "member_removed"
  | "club_updated"
  | "goal_pending"
  | "goal_canceled"
  | "reaction";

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
 * description, emoji). goal_pending / goal_canceled carry `goal`. A "checkin"
 * item has `reactions` (per emoji, with who) and `myReaction` (task 023); a
 * "reaction" item (someone else's check-in only) has `reaction`. Other types
 * may arrive: unknown ones are not shown.
 */
export interface Activity {
  id: string;
  type: string;
  createdAt: string;
  actor: ActivityActor;
  checkIn: CheckIn | null;
  changedFields: string[];
  goal: ActivityGoal | null;
  reactions: ReactionGroup[];
  myReaction: string | null;
  reaction: ActivityReaction | null;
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
