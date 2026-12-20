import { useState } from "react";
import { Button } from "@/components/button";
import { Skeleton } from "@/components/skeleton";
import { useClubPresence } from "@/hooks/use-club-presence";
import { cn } from "@/lib/utils";
import { toApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import type { PeriodProgress } from "@/types/progress";
import type { MemberSummary } from "../api/progress-api";
import { useClubProgress } from "../api/use-progress";
import { FriendCalendarDialog } from "./friend-calendar-dialog";
import type { BackdateEntry } from "./history-calendar";
import { GoalBox } from "./goal-box";
import { MyCalendarCard } from "./my-calendar-card";
import { StreakCard } from "./streak-card";
import { TodayCard } from "./today-card";

export interface ClubTodayProps {
  clubId: string;
  emoji?: string;
  /**
   * "ยกเลิก Check-in" on today's or yesterday's check-in in my calendar's
   * popup ([C #42], [C #52]). The page owns the confirm dialog (it belongs to
   * the check-ins feature).
   */
  onCancelCheckIn?: (checkIn: CheckIn, yesterday: boolean) => void;
  /** "✏️ แก้ข้อความ" in today's popup ([C #52]); the page owns the dialog. */
  onEditCheckIn?: (checkIn: CheckIn) => void;
  /** Bump to open today's popup in my calendar ([C #52]). */
  openToday?: number;
  /**
   * "✓ Check-in ย้อนหลัง" in yesterday's box in my calendar, while yesterday
   * can be backdated ([C #63]); the page owns the sheet.
   */
  backdate?: BackdateEntry;
  /**
   * The page's 3-column grid from 1200px (Layout D, [C #65]): the cards become
   * its items (this wrapper has no box there) in row 1 today | streak | goal,
   * equal and fixed in height with their lists scrolling inside, and my
   * calendar in row 2, column 1. Below 1200px they are laid out as before.
   */
  desktopGrid?: boolean;
  /**
   * "✓ Check-in วันนี้" in today's box in my calendar while I have not checked
   * in ([C #66]); the page opens the sheet (it belongs to the check-ins feature).
   */
  onCheckInToday?: () => void;
}

const GRID = "grid grid-cols-[repeat(auto-fit,minmax(260px,1fr))] gap-[18px]";
const PAGE_GRID = "min-[1200px]:contents";
const PLACE = {
  today: "min-[1200px]:col-start-1 min-[1200px]:row-start-1",
  streak: "min-[1200px]:col-start-2 min-[1200px]:row-start-1",
  goal: "min-[1200px]:col-start-3 min-[1200px]:row-start-1",
  calendar: "min-[1200px]:col-start-1 min-[1200px]:row-start-2",
} as const;

/**
 * The club page's progress cards (Look D club.dc.html): today's card, this
 * period's goal box (US-7.1), my calendar and my streak (US-7.2), and a
 * friend's calendar opened from their row ([C #34]).
 */
export function ClubToday({
  clubId,
  emoji,
  onCancelCheckIn,
  onEditCheckIn,
  openToday,
  backdate,
  desktopGrid = false,
  onCheckInToday,
}: ClubTodayProps) {
  const progress = useClubProgress(clubId);
  const presence = useClubPresence(clubId);
  const [friend, setFriend] = useState<{ member: MemberSummary; progress: PeriodProgress } | null>(
    null,
  );
  if (progress.isPending) {
    return (
      <div
        aria-busy="true"
        aria-label="กำลังโหลดสถานะวันนี้"
        className={cn(GRID, desktopGrid && PAGE_GRID)}
      >
        <Skeleton className="h-[300px] rounded-card" />
        <Skeleton className="h-[300px] rounded-card" />
      </div>
    );
  }
  if (progress.isError) {
    return (
      <div
        role="alert"
        className={cn(
          "flex flex-col items-start gap-3 rounded-card bg-card p-6",
          desktopGrid && "min-[1200px]:col-span-3",
        )}
      >
        <p className="m-0">โหลดสถานะวันนี้ไม่สำเร็จ: {toApiError(progress.error).message}</p>
        <Button
          intent="secondary"
          onClick={() => {
            void progress.refetch();
          }}
        >
          ลองใหม่
        </Button>
      </div>
    );
  }
  const me = progress.data.members.find((m) => m.member.isMe);
  return (
    <div className={cn(GRID, desktopGrid && PAGE_GRID)}>
      <TodayCard
        clubId={clubId}
        emoji={emoji}
        progress={progress.data}
        presence={presence}
        fill={desktopGrid}
        className={desktopGrid ? PLACE.today : undefined}
      />
      <GoalBox
        progress={progress.data}
        presence={presence}
        onOpenMember={(member, p) => {
          setFriend({ member, progress: p });
        }}
        fill={desktopGrid}
        className={desktopGrid ? PLACE.goal : undefined}
      />
      {me ? (
        <MyCalendarCard
          clubId={clubId}
          myId={me.member.id}
          myProgress={me.progress}
          onCancelCheckIn={onCancelCheckIn}
          onEditCheckIn={onEditCheckIn}
          openToday={openToday}
          backdate={backdate}
          className={desktopGrid ? PLACE.calendar : undefined}
          onCheckInToday={onCheckInToday}
        />
      ) : null}
      <StreakCard progress={progress.data} className={desktopGrid ? PLACE.streak : undefined} />
      {friend ? (
        <FriendCalendarDialog
          clubId={clubId}
          member={friend.member}
          progress={friend.progress}
          onClose={() => {
            setFriend(null);
          }}
        />
      ) : null}
    </div>
  );
}
