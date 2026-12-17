import { useState } from "react";
import { Button } from "@/components/button";
import { Skeleton } from "@/components/skeleton";
import { toApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import type { PeriodProgress } from "@/types/progress";
import type { MemberSummary } from "../api/progress-api";
import { useClubProgress } from "../api/use-progress";
import { FriendCalendarDialog } from "./friend-calendar-dialog";
import { GoalBox } from "./goal-box";
import { MyCalendarCard } from "./my-calendar-card";
import { StreakCard } from "./streak-card";
import { TodayCard } from "./today-card";

export interface ClubTodayProps {
  clubId: string;
  emoji?: string;
  /**
   * Tapping "ยกเลิก" on yesterday's check-in in my calendar ([C #42]). The
   * page owns the confirm dialog (it belongs to the check-ins feature).
   */
  onCancelCheckIn?: (checkIn: CheckIn) => void;
}

const GRID = "grid grid-cols-[repeat(auto-fit,minmax(280px,1fr))] gap-[18px]";

/**
 * The club page's progress cards (Look D club.dc.html): today's card, this
 * period's goal box (US-7.1), my calendar and my streak (US-7.2), and a
 * friend's calendar opened from their row ([C #34]).
 */
export function ClubToday({ clubId, emoji, onCancelCheckIn }: ClubTodayProps) {
  const progress = useClubProgress(clubId);
  const [friend, setFriend] = useState<{ member: MemberSummary; progress: PeriodProgress } | null>(
    null,
  );
  if (progress.isPending) {
    return (
      <div aria-busy="true" aria-label="กำลังโหลดสถานะวันนี้" className={GRID}>
        <Skeleton className="h-[300px] rounded-card" />
        <Skeleton className="h-[300px] rounded-card" />
      </div>
    );
  }
  if (progress.isError) {
    return (
      <div role="alert" className="flex flex-col items-start gap-3 rounded-card bg-card p-6">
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
    <div className={GRID}>
      <TodayCard clubId={clubId} emoji={emoji} progress={progress.data} />
      <GoalBox
        progress={progress.data}
        onOpenMember={(member, p) => {
          setFriend({ member, progress: p });
        }}
      />
      {me ? (
        <MyCalendarCard
          clubId={clubId}
          myId={me.member.id}
          myProgress={me.progress}
          onCancelCheckIn={onCancelCheckIn}
        />
      ) : null}
      <StreakCard progress={progress.data} />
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
