import { useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { useSession } from "@/features/auth";
import { CheckInControl } from "@/features/checkins";
import { ClubList, ClubsLeftToday, clubKeys } from "@/features/clubs";
import { progressKeys } from "@/features/progress";
import { TodayGreeting } from "@/components/today-greeting";
import { usePageVisible } from "@/hooks/use-page-visible";
import { useServerToday } from "@/hooks/use-server-today";

/**
 * Look D: docs/product/mockups/home.dc.html (US-3.3).
 * Motion (task 064, PRD 7.1 M14-M15, [C #64]): calm. Cards rise in once, a flower and a leaf at the
 * top, a 🔥 on each card; a hidden tab pauses the loops (data-motion-paused). The wrapper is
 * `display: contents`, so the page lays out exactly as before.
 */
export function HomePage() {
  const { data: user } = useSession();
  const { data: today } = useServerToday();
  const visible = usePageVisible();
  const qc = useQueryClient();
  const refresh = useCallback(() => {
    void qc.invalidateQueries({ queryKey: clubKeys.all });
    void qc.invalidateQueries({ queryKey: progressKeys.all });
  }, [qc]);
  return (
    <div data-motion-paused={visible ? undefined : "true"} className="contents">
      <TodayGreeting today={today} name={user?.displayName}>
        <ClubsLeftToday />
      </TodayGreeting>
      <ClubList
        renderAction={(club) => (
          <CheckInControl clubId={club.id} checkIn={club.myCheckIn} onChanged={refresh} block />
        )}
      />
    </div>
  );
}
