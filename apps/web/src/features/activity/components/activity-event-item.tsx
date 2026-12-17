import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import { formatThaiDate, parseAppDate } from "@/lib/thai-date";
import { goalLabel, goalLabelWithIcon } from "@/lib/goal-label";
import type { Activity, ActivityEventType } from "../api/activity-api";
import { changedFieldsLabel } from "../utils/events";
import { ActivityTime } from "./activity-time";

export interface ActivityEventItemProps {
  activity: Activity & { type: ActivityEventType };
  now: Date;
  /** Just arrived: slides in with a highlight (PRD 7.1 M2). */
  fresh?: boolean;
}

const ICON: Record<ActivityEventType, string> = {
  member_joined: "👋",
  member_left: "🚪",
  member_removed: "🚫",
  club_updated: "✏️",
  goal_pending: "🗓️",
  goal_canceled: "↩️",
  reaction: "🔥", // the item's own emoji is shown instead (below)
};

const CHIP = "rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap";

/**
 * A club event in the feed (Look D club-updates.dc.html "กติการวมรายการ"):
 * a member joined, left or was removed, the owner edited the club, set a
 * goal that starts later or took it back (US-9.1 AC1, [C #37]). The wording
 * follows the PRD; "X กด 🔥 ให้ Check-in ของ Y" is a reaction to someone
 * else's check-in (US-9.1 AC1, [C #37], task 023); a member who left since says "ออกจาก Club แล้ว" on their
 * other items (US-5.1 AC4) but not on the item that says they left.
 */
export function ActivityEventItem({ activity, now, fresh }: ActivityEventItemProps) {
  const { actor, type, goal, reaction } = activity;
  const name = (
    <b className="break-words">{actor.isMe ? `${actor.displayName} (คุณ)` : actor.displayName}</b>
  );
  let text: ReactNode;
  switch (type) {
    case "member_joined":
      text = <>{name} เข้าร่วม Club</>;
      break;
    case "member_left":
      text = <>{name} ออกจาก Club</>;
      break;
    case "member_removed":
      text = <>{name} ถูกลบออกจาก Club</>;
      break;
    case "club_updated":
      text = (
        <>
          {name} แก้ข้อมูล Club: {changedFieldsLabel(activity.changedFields)}
        </>
      );
      break;
    case "goal_pending":
      text =
        goal?.effectiveFrom != null ? (
          <>
            ตั้งแต่ <b>{formatThaiDate(parseAppDate(goal.effectiveFrom))}</b> เป้าของ Club จะเปลี่ยนเป็น{" "}
            <b>{goalLabelWithIcon(goal)}</b>
          </>
        ) : null;
      break;
    case "goal_canceled":
      text = goal ? (
        <>
          {name} ยกเลิกเป้าใหม่ เป้ายังเป็น <b>{goalLabel(goal)}</b> เหมือนเดิม
        </>
      ) : null;
      break;
    case "reaction":
      text = reaction ? (
        <>
          {name} กด {reaction.emoji} ให้ Check-in ของ{" "}
          <b className="break-words">
            {reaction.owner.isMe
              ? `${reaction.owner.displayName} (คุณ)`
              : reaction.owner.displayName}
          </b>
        </>
      ) : null;
      break;
  }
  if (text === null) return null;
  const showLeftChip = actor.hasLeft && type !== "member_left" && type !== "member_removed";
  return (
    <li
      data-activity-id={activity.id}
      className={cn("flex gap-3 rounded-input px-2 py-1.5", fresh && "animate-slide-in")}
    >
      <span
        aria-hidden="true"
        className="flex size-8 shrink-0 items-center justify-center rounded-full bg-subtle text-base"
      >
        {type === "reaction" && reaction ? reaction.emoji : ICON[type]}
      </span>
      <p className="m-0 flex min-w-0 flex-1 flex-wrap items-center gap-x-1.5 gap-y-1 self-center text-sm">
        <span className="break-words">{text}</span>
        {showLeftChip ? (
          <span className={`${CHIP} bg-subtle text-muted-strong`}>ออกจาก Club แล้ว</span>
        ) : null}
        <ActivityTime createdAt={activity.createdAt} now={now} />
      </p>
    </li>
  );
}
