import { Button } from "@/components/button";
import { Skeleton } from "@/components/skeleton";
import { toApiError } from "@/service/api-error";
import { useClubProgress } from "../api/use-progress";
import { GoalBox } from "./goal-box";
import { TodayCard } from "./today-card";

export interface ClubTodayProps {
  clubId: string;
  emoji?: string;
}

const GRID = "grid grid-cols-[repeat(auto-fit,minmax(280px,1fr))] gap-[18px]";

/** The club page's first row: today's card and this period's goal box (US-7.1). */
export function ClubToday({ clubId, emoji }: ClubTodayProps) {
  const progress = useClubProgress(clubId);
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
  return (
    <div className={GRID}>
      <TodayCard clubId={clubId} emoji={emoji} progress={progress.data} />
      <GoalBox progress={progress.data} />
    </div>
  );
}
