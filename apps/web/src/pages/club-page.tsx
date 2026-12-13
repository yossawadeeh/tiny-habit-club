import { useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { useParams } from "react-router-dom";
import { BackdateBar, CheckInControl, checkInKeys } from "@/features/checkins";
import { ClubHeader, ClubLoader, InviteLinkCard, clubKeys } from "@/features/clubs";
import { ClubToday, progressKeys } from "@/features/progress";

/** Club page (Look D DailyClub). Calendar arrives with 016, activity and chat with F9/F10. */
export function ClubPage() {
  const { clubId = "" } = useParams();
  const qc = useQueryClient();
  const refresh = useCallback(() => {
    void qc.invalidateQueries({ queryKey: clubKeys.all });
    void qc.invalidateQueries({ queryKey: checkInKeys.all });
    void qc.invalidateQueries({ queryKey: progressKeys.all });
  }, [qc]);
  return (
    <ClubLoader clubId={clubId}>
      {(club) => (
        <>
          <ClubHeader club={club} />
          <BackdateBar clubId={club.id} onChanged={refresh} />
          <CheckInControl clubId={club.id} checkIn={club.myCheckIn} onChanged={refresh} />
          <ClubToday clubId={club.id} emoji={club.emoji} />
          <InviteLinkCard club={club} />
        </>
      )}
    </ClubLoader>
  );
}
