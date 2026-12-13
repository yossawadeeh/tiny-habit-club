import { useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { useSession } from "@/features/auth";
import { CheckInControl } from "@/features/checkins";
import { ClubList, clubKeys } from "@/features/clubs";
import { formatThaiDate, thaiWeekdayName } from "@/lib/thai-date";

/** Look D: docs/design/look-d/DailyHome.dc.html (US-3.3). */
export function HomePage() {
  const { data: user } = useSession();
  const now = new Date();
  const qc = useQueryClient();
  const refresh = useCallback(() => {
    void qc.invalidateQueries({ queryKey: clubKeys.all });
  }, [qc]);
  return (
    <>
      <div className="flex flex-col gap-1.5">
        <span className="text-[15px] text-muted">{formatThaiDate(now)}</span>
        <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
          สวัสดีวัน{thaiWeekdayName(now)} {user?.displayName} 👋
        </h1>
      </div>
      <ClubList
        renderAction={(club) => (
          <CheckInControl clubId={club.id} checkIn={club.myCheckIn} onChanged={refresh} block />
        )}
      />
    </>
  );
}
