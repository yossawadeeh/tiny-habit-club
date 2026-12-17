import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useState } from "react";
import { useParams } from "react-router-dom";
import { BackdateBar, CancelCheckInDialog, CheckInControl, checkInKeys } from "@/features/checkins";
import { ClubHeader, ClubLoader, InviteLinkCard, clubKeys } from "@/features/clubs";
import { ClubToday, progressKeys } from "@/features/progress";
import type { CheckIn } from "@/types/check-in";

/** Club page (Look D club.dc.html). Activity and chat arrive with F9/F10. */
export function ClubPage() {
  const { clubId = "" } = useParams();
  const qc = useQueryClient();
  // Yesterday's check-in being cancelled from my calendar ([C #42]).
  const [cancelling, setCancelling] = useState<CheckIn | null>(null);
  const refresh = useCallback(() => {
    void qc.invalidateQueries({ queryKey: clubKeys.all });
    void qc.invalidateQueries({ queryKey: checkInKeys.all });
    void qc.invalidateQueries({ queryKey: progressKeys.all });
  }, [qc]);
  const closeCancel = useCallback(() => {
    setCancelling(null);
  }, []);
  return (
    <ClubLoader clubId={clubId}>
      {(club) => (
        <>
          <ClubHeader club={club} />
          <BackdateBar clubId={club.id} onChanged={refresh} />
          <CheckInControl clubId={club.id} checkIn={club.myCheckIn} onChanged={refresh} />
          <ClubToday clubId={club.id} emoji={club.emoji} onCancelCheckIn={setCancelling} />
          <InviteLinkCard club={club} />
          {cancelling ? (
            <CancelCheckInDialog
              clubId={club.id}
              checkIn={cancelling}
              yesterday
              onClose={closeCancel}
              onChanged={refresh}
            />
          ) : null}
        </>
      )}
    </ClubLoader>
  );
}
