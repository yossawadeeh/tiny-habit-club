import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useState } from "react";
import { useParams } from "react-router-dom";
import { useSession } from "@/features/auth";
import {
  BackdateBar,
  CancelCheckInDialog,
  CheckInControl,
  EditMessageDialog,
  checkInKeys,
} from "@/features/checkins";
import { ClubHeader, ClubLoader, InviteLinkCard, clubKeys } from "@/features/clubs";
import { ClubToday, progressKeys } from "@/features/progress";
import { useServerToday } from "@/hooks/use-server-today";
import { formatThaiDate, parseAppDate, thaiWeekdayName } from "@/lib/thai-date";
import type { CheckIn } from "@/types/check-in";

/** Club page (Look D club.dc.html). Activity and chat arrive with F9/F10. */
export function ClubPage() {
  const { clubId = "" } = useParams();
  const qc = useQueryClient();
  const { data: user } = useSession();
  const { data: today } = useServerToday();
  const day = today ? parseAppDate(today) : null;
  const greeting = day
    ? `สวัสดีวัน${thaiWeekdayName(day)} ${user?.displayName ?? ""} 👋 · ${formatThaiDate(day)}`
    : undefined;
  // A check-in being cancelled or edited from my calendar's popup ([C #42], [C #52]).
  const [cancelling, setCancelling] = useState<{ checkIn: CheckIn; yesterday: boolean } | null>(
    null,
  );
  const [editing, setEditing] = useState<CheckIn | null>(null);
  // Bumped by the "✅ ทำแล้ว" chip to open today's popup in my calendar.
  const [openToday, setOpenToday] = useState(0);
  const refresh = useCallback(() => {
    void qc.invalidateQueries({ queryKey: clubKeys.all });
    void qc.invalidateQueries({ queryKey: checkInKeys.all });
    void qc.invalidateQueries({ queryKey: progressKeys.all });
  }, [qc]);
  const closeDialogs = useCallback(() => {
    setCancelling(null);
    setEditing(null);
  }, []);
  const cancel = useCallback((checkIn: CheckIn, yesterday: boolean) => {
    setCancelling({ checkIn, yesterday });
  }, []);
  const openTodayPopup = useCallback(() => {
    setOpenToday((n) => n + 1);
  }, []);
  return (
    <ClubLoader clubId={clubId}>
      {(club) => (
        <>
          <ClubHeader
            club={club}
            greeting={greeting}
            checkIn={
              <CheckInControl
                clubId={club.id}
                checkIn={club.myCheckIn}
                onChanged={refresh}
                onOpen={openTodayPopup}
              />
            }
          />
          <BackdateBar clubId={club.id} onChanged={refresh} />
          <ClubToday
            clubId={club.id}
            emoji={club.emoji}
            onCancelCheckIn={cancel}
            onEditCheckIn={setEditing}
            openToday={openToday}
          />
          <InviteLinkCard club={club} />
          {cancelling ? (
            <CancelCheckInDialog
              clubId={club.id}
              checkIn={cancelling.checkIn}
              yesterday={cancelling.yesterday}
              onClose={closeDialogs}
              onChanged={refresh}
            />
          ) : null}
          {editing ? (
            <EditMessageDialog
              clubId={club.id}
              checkIn={editing}
              onClose={closeDialogs}
              onChanged={refresh}
            />
          ) : null}
        </>
      )}
    </ClubLoader>
  );
}
