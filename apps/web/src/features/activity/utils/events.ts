import type { Activity, ActivityEventType } from "../api/activity-api";

const EVENT_TYPES: ReadonlySet<string> = new Set<ActivityEventType>([
  "member_joined",
  "member_left",
  "member_removed",
  "club_updated",
  "goal_pending",
  "goal_canceled",
  "reaction",
]);

/** An item of the club's own events (member or club change), not a check-in. */
export function isEventActivity(a: Activity): a is Activity & { type: ActivityEventType } {
  return EVENT_TYPES.has(a.type);
}

const FIELD_LABEL: Record<string, string> = {
  name: "ชื่อ",
  description: "คำอธิบาย",
  emoji: "Emoji",
};

/** "ชื่อ, Emoji" — what a club_updated item says was changed (US-9.1 AC1, [C #37]). */
export function changedFieldsLabel(fields: readonly string[]): string {
  return fields.map((f) => FIELD_LABEL[f] ?? f).join(", ");
}
