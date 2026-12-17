import { Avatar } from "@/components/avatar";
import { CheckInPhotoImage } from "@/components/check-in-photo-image";
import { cn } from "@/lib/utils";
import { formatThaiDate, parseAppDate } from "@/lib/thai-date";
import type { CheckIn } from "@/types/check-in";
import type { Activity } from "../api/activity-api";
import { ActivityTime } from "./activity-time";
import { ReactionBar } from "./reaction-bar";

export interface ActivityItemProps {
  clubId: string;
  activity: Activity & { checkIn: CheckIn };
  now: Date;
  /** Just arrived: slides in with a highlight (PRD 7.1 M2). */
  fresh?: boolean;
  onOpenPhoto: (activity: Activity) => void;
  /** Give, change or (null) take back my reaction to this check-in. */
  onReact: (emoji: string | null) => void;
}

const CHIP = "rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap";

/**
 * A check-in in the feed (Look D club.dc.html "⚡ Activity"): the member's
 * current name and picture, when ("5 นาทีที่แล้ว", PRD 7.3), the message with
 * "แก้ไขแล้ว", "ย้อนหลัง" for a backdated one (US-6.2 AC3), "ออกจาก Club แล้ว"
 * for someone who left (US-5.1 AC4) and a thumbnail that opens the full photo
 * (US-6.1 AC1.7), then its reactions (US-8.1).
 */
export function ActivityItem({
  clubId,
  activity,
  now,
  fresh,
  onOpenPhoto,
  onReact,
}: ActivityItemProps) {
  const { actor, checkIn } = activity;
  const name = actor.isMe ? `${actor.displayName} (คุณ)` : actor.displayName;
  return (
    <li
      data-activity-id={activity.id}
      className={cn("flex gap-3 rounded-input px-2 py-1.5", fresh && "animate-slide-in")}
    >
      <Avatar name={actor.displayName} src={actor.avatarUrl} size="sm" />
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <p className="m-0 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-sm">
          <b className="break-words">{name}</b>
          {actor.hasLeft ? (
            <span className={`${CHIP} bg-subtle text-muted-strong`}>ออกจาก Club แล้ว</span>
          ) : null}
          <span>Check-in{checkIn.hasPhoto ? " 📸" : ""}</span>
          {checkIn.isBackdated ? (
            <span className={`${CHIP} bg-peach text-brand-deep`}>
              ↩️ ย้อนหลัง {formatThaiDate(parseAppDate(checkIn.date))}
            </span>
          ) : null}
          <ActivityTime createdAt={activity.createdAt} now={now} />
        </p>
        {checkIn.message ? (
          <p className="m-0 text-sm break-words">
            “{checkIn.message}”
            {checkIn.editedAt ? <span className="text-xs text-muted"> · แก้ไขแล้ว</span> : null}
          </p>
        ) : null}
        {checkIn.hasPhoto ? (
          <button
            type="button"
            aria-label={`ดูรูป Check-in ของ ${actor.displayName}`}
            className="h-[110px] w-full max-w-sm cursor-pointer overflow-hidden rounded-input border-0 bg-subtle p-0"
            onClick={() => {
              onOpenPhoto(activity);
            }}
          >
            <CheckInPhotoImage
              clubId={clubId}
              checkInId={checkIn.id}
              alt=""
              fallback="🖼️ โหลดรูปไม่ได้"
              className="size-full object-cover"
            />
          </button>
        ) : null}
        <ReactionBar
          reactions={activity.reactions}
          myReaction={activity.myReaction}
          onReact={onReact}
        />
      </div>
    </li>
  );
}
