import { useState } from "react";
import { Avatar } from "@/components/avatar";
import { Bump } from "@/components/bump";
import { CheckInPhotoImage } from "@/components/check-in-photo-image";
import { PhotoViewer } from "@/components/photo-viewer";
import { onlineCount, useJustOnline, type ClubPresence } from "@/hooks/use-club-presence";
import { useFreshKeys } from "@/hooks/use-fresh-keys";
import { usePageVisible } from "@/hooks/use-page-visible";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";
import { formatThaiTime } from "@/lib/thai-date";
import { progressPercent } from "@/lib/progress";
import type { CheckIn } from "@/types/check-in";
import type { ClubProgress } from "../api/progress-api";
import { memberName } from "../utils/member-name";
import { OVER_GOAL } from "../utils/over-goal";

export interface TodayCardProps {
  clubId: string;
  /** The club's emoji, shown large like Look D's 👟. */
  emoji?: string;
  progress: ClubProgress;
  /** Who is online (task 042); without it, or before the first snapshot, no dots or count. */
  presence?: ClubPresence;
  /**
   * In the page's grid from 1200px (Layout D, [C #65]): the card takes its
   * row's fixed height, "ทำแล้ว" scrolls inside and "ยังไม่ทำ" stays at the
   * bottom as one row of avatars and "+N". Below 1200px nothing changes.
   */
  fill?: boolean;
  className?: string;
}

/**
 * How many avatars fit the one-row "ยังไม่ทำ" strip from 1200px: the card is
 * about 272px wide at 1200px, room for five 32px circles. With more, four
 * show and the fifth place says "+N".
 */
export const NOT_DONE_ROW = 5;

/**
 * "☀️ วันนี้ของ Club" (US-7.1 AC1, Look D club.dc.html): who checked in today,
 * with the time and a photo thumbnail (US-6.1 AC1.7), and who hasn't yet,
 * a green dot on whoever is online and "ออนไลน์ X คน" (US-11.1 AC2).
 */
export function TodayCard({
  clubId,
  emoji,
  progress,
  presence,
  fill = false,
  className,
}: TodayCardProps) {
  const [photo, setPhoto] = useState<CheckIn | null>(null);
  const done = progress.checkedIn.length;
  const total = progress.memberCount;
  // M3 (PRD 7.1): whoever just moved to "ทำแล้ว" pops in, with or without a live event.
  const reduced = useReducedMotion();
  // M16 ([C #70]): the club emoji bobs; a hidden tab pauses it (data-motion-paused reaches only descendants).
  const visible = usePageVisible();
  const justOnline = useJustOnline(presence);
  const justDone = useFreshKeys(progress.checkedIn.map((c) => c.member.id));
  const isOnline = (id: string) => presence?.members.get(id)?.online === true;
  const online = presence?.ready
    ? onlineCount(presence, [
        ...progress.checkedIn.map((c) => c.member.id),
        ...progress.notCheckedIn.map((m) => m.id),
      ])
    : null;
  // From 1200px, past the row's room: four avatars, then "+N" for the rest.
  const notDone = progress.notCheckedIn.length;
  const shown = fill && notDone > NOT_DONE_ROW ? NOT_DONE_ROW - 1 : notDone;
  return (
    <section
      aria-labelledby="today-card-title"
      className={cn(
        "flex min-h-[300px] flex-col gap-2.5 rounded-card bg-sun p-[22px]",
        fill && "min-[1200px]:h-full min-[1200px]:min-h-0 min-[1200px]:overflow-hidden",
        className,
      )}
    >
      <h2 id="today-card-title" className="m-0 text-[15px] font-bold">
        ☀️ วันนี้ของ Club
      </h2>
      <div className="flex items-end justify-between gap-3">
        <div className="flex flex-col gap-0.5">
          <span
            data-testid="today-checked-in-count"
            className={cn(
              "text-[60px] leading-none font-extrabold tracking-tight",
              // The row's height is fixed: "17/30 คน" stays on one line in the narrow card.
              fill && "min-[1200px]:text-[44px] min-[1200px]:whitespace-nowrap",
            )}
          >
            <Bump value={done}>{done}</Bump>/{total}{" "}
            <span className="text-[22px] font-bold">คน</span>
          </span>
          <span className="text-sm text-warn-ink">ทำแล้ววันนี้</span>
        </div>
        {emoji ? (
          <span
            aria-hidden="true"
            data-motion-paused={visible ? undefined : "true"}
            className={cn("text-[56px] leading-none", fill && "min-[1200px]:text-[44px]")}
          >
            <span className={cn("block", !reduced && "animate-bob")}>{emoji}</span>
          </span>
        ) : null}
      </div>
      <div aria-hidden="true" className="h-3 overflow-hidden rounded-full bg-sun-strong">
        <div
          className="h-3 rounded-full bg-brand transition-[width] duration-[600ms] ease-bar"
          style={{ width: `${String(progressPercent(done, total))}%` }}
        />
      </div>
      <div
        className={cn(
          "flex flex-col gap-3 rounded-input bg-card/60 p-3",
          fill && "min-[1200px]:min-h-0 min-[1200px]:flex-1",
        )}
      >
        <div
          className={cn(
            "flex flex-col gap-1.5",
            fill && "min-[1200px]:min-h-0 min-[1200px]:flex-1",
          )}
        >
          <h3 className="m-0 text-xs font-bold text-warn-ink">ทำแล้ว</h3>
          {done === 0 ? (
            <p className="m-0 text-sm text-warn-ink">ยังไม่มีใครทำวันนี้ เป็นคนแรกเลย!</p>
          ) : (
            <ul
              aria-label="รายชื่อคนที่ทำแล้ววันนี้"
              // Focusable so keyboard users can scroll it (Safari doesn't focus scroll boxes).
              // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex
              tabIndex={0}
              className={cn(
                "m-0 flex max-h-48 list-none flex-col gap-1.5 overflow-y-auto p-0 pr-1",
                fill && "min-[1200px]:max-h-none min-[1200px]:min-h-0 min-[1200px]:flex-1",
              )}
            >
              {progress.checkedIn.map(({ member, checkIn, overGoal }) => (
                <li
                  key={member.id}
                  className={cn(
                    "flex min-h-11 items-center gap-2.5",
                    justDone.has(member.id) && !reduced && "animate-pop",
                  )}
                >
                  <Avatar
                    name={member.displayName}
                    src={member.avatarUrl}
                    size="sm"
                    online={isOnline(member.id)}
                    justOnline={justOnline.has(member.id)}
                  />
                  <span className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate text-sm font-bold">{memberName(member)}</span>
                    <span className="text-xs text-warn-ink">
                      ทำแล้ว เมื่อ {formatThaiTime(new Date(checkIn.createdAt))}
                      {checkIn.isBackdated ? " · ย้อนหลัง" : ""}
                      {overGoal ? ` · ${OVER_GOAL}` : ""}
                    </span>
                  </span>
                  {checkIn.hasPhoto ? (
                    <button
                      type="button"
                      aria-label={`ดูรูป Check-in ของ ${member.displayName}`}
                      className="size-11 shrink-0 cursor-pointer overflow-hidden rounded-[10px] border-0 bg-subtle p-0"
                      onClick={() => {
                        setPhoto(checkIn);
                      }}
                    >
                      <CheckInPhotoImage
                        clubId={clubId}
                        checkInId={checkIn.id}
                        alt=""
                        fallback="🖼️"
                        className="size-full object-cover"
                      />
                    </button>
                  ) : null}
                </li>
              ))}
            </ul>
          )}
        </div>
        <div className="flex shrink-0 flex-col gap-1.5">
          <div className="flex items-baseline justify-between gap-2">
            <h3 className="m-0 text-xs font-bold text-warn-ink">ยังไม่ทำ</h3>
            {online === null ? null : (
              <span data-testid="online-count" className="text-xs font-bold whitespace-nowrap">
                <span aria-hidden="true">🟢 </span>ออนไลน์ {online} คน
              </span>
            )}
          </div>
          {progress.notCheckedIn.length === 0 ? (
            <p className="m-0 text-sm text-warn-ink">ทุกคนทำแล้ว 🎉</p>
          ) : (
            <ul
              aria-label="รายชื่อคนที่ยังไม่ทำวันนี้"
              className={cn(
                "m-0 flex list-none flex-wrap gap-1 p-0",
                fill && "min-[1200px]:flex-nowrap",
              )}
            >
              {progress.notCheckedIn.map((member, i) => (
                <li
                  key={member.id}
                  className={cn("opacity-75", i >= shown && "min-[1200px]:hidden")}
                >
                  <Avatar
                    name={member.displayName}
                    src={member.avatarUrl}
                    size="sm"
                    online={isOnline(member.id)}
                    justOnline={justOnline.has(member.id)}
                  />
                </li>
              ))}
              {shown < notDone ? (
                <li className="hidden min-[1200px]:flex">
                  <span
                    role="img"
                    aria-label={`และอีก ${String(notDone - shown)} คน`}
                    className="flex size-8 items-center justify-center rounded-full bg-card text-xs font-extrabold text-warn-ink"
                  >
                    +{notDone - shown}
                  </span>
                </li>
              ) : null}
            </ul>
          )}
        </div>
      </div>
      {photo ? (
        <PhotoViewer
          clubId={clubId}
          checkIn={photo}
          onClose={() => {
            setPhoto(null);
          }}
        />
      ) : null}
    </section>
  );
}
