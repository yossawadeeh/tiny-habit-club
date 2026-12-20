import { useState } from "react";
import { Button } from "@/components/button";
import { Skeleton } from "@/components/skeleton";
import { toApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import { useMemberHistory } from "../api/use-progress";
import { HistoryCalendar, type BackdateEntry } from "./history-calendar";

export interface MemberCalendarProps {
  clubId: string;
  memberId: string;
  /** My own calendar only ([C #42], [C #52]). */
  onCancelCheckIn?: (checkIn: CheckIn, yesterday: boolean) => void;
  onEditCheckIn?: (checkIn: CheckIn) => void;
  openToday?: number;
  /** My own calendar only ([C #63]). */
  backdate?: BackdateEntry;
  /** My own calendar only ([C #66]). */
  onCheckInToday?: () => void;
}

/** Loads a member's month and keeps which month is shown (starts at this month). */
export function MemberCalendar({
  clubId,
  memberId,
  onCancelCheckIn,
  onEditCheckIn,
  openToday,
  backdate,
  onCheckInToday,
}: MemberCalendarProps) {
  const [month, setMonth] = useState<string | null>(null);
  // My calendar (the one that can cancel) keeps "yesterday" current.
  const history = useMemberHistory(clubId, memberId, month, {
    everyMinute: onCancelCheckIn !== undefined,
  });
  if (history.isPending) {
    return (
      <div aria-busy="true" aria-label="กำลังโหลดปฏิทิน" className="flex flex-col gap-2">
        <Skeleton className="h-11 w-full" />
        <Skeleton className="h-[230px] w-full" />
      </div>
    );
  }
  if (history.isError) {
    return (
      <div role="alert" className="flex flex-col items-start gap-3">
        <p className="m-0 text-sm">โหลดปฏิทินไม่สำเร็จ: {toApiError(history.error).message}</p>
        <Button
          intent="secondary"
          size="sm"
          onClick={() => {
            void history.refetch();
          }}
        >
          ลองใหม่
        </Button>
      </div>
    );
  }
  return (
    <HistoryCalendar
      clubId={clubId}
      history={history.data}
      loadingMonth={history.isPlaceholderData}
      onMonthChange={setMonth}
      onCancelCheckIn={onCancelCheckIn}
      onEditCheckIn={onEditCheckIn}
      openToday={openToday}
      backdate={backdate}
      onCheckInToday={onCheckInToday}
    />
  );
}
