import { useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { useSession } from "@/features/auth";
import { CheckInControl } from "@/features/checkins";
import { ClubList, ClubsLeftToday, clubKeys } from "@/features/clubs";
import { progressKeys } from "@/features/progress";
import { TodayGreeting } from "@/components/today-greeting";
import { useServerToday } from "@/hooks/use-server-today";

/** Look D: docs/design/look-d/DailyHome.dc.html (US-3.3). */
export function HomePage() {
  const { data: user } = useSession();
  const { data: today } = useServerToday();
  const qc = useQueryClient();
  const refresh = useCallback(() => {
    void qc.invalidateQueries({ queryKey: clubKeys.all });
    void qc.invalidateQueries({ queryKey: progressKeys.all });
  }, [qc]);
  return (
    <>
      <TodayGreeting today={today} name={user?.displayName}>
        <ClubsLeftToday />
      </TodayGreeting>
      <ClubList
        renderAction={(club) => (
          <CheckInControl clubId={club.id} checkIn={club.myCheckIn} onChanged={refresh} block />
        )}
      />
    </>
  );
}
