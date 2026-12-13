import { useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { useParams } from "react-router-dom";
import { BackdateBar, CheckInControl, checkInKeys } from "@/features/checkins";
import { ClubHeader, ClubLoader, InviteLinkCard, clubKeys } from "@/features/clubs";

/** Club page. Progress, activity and chat arrive in weeks 2–4. */
export function ClubPage() {
  const { clubId = "" } = useParams();
  const qc = useQueryClient();
  const refresh = useCallback(() => {
    void qc.invalidateQueries({ queryKey: clubKeys.all });
    void qc.invalidateQueries({ queryKey: checkInKeys.all });
  }, [qc]);
  return (
    <ClubLoader clubId={clubId}>
      {(club) => (
        <>
          <ClubHeader club={club} />
          <BackdateBar clubId={club.id} onChanged={refresh} />
          <CheckInControl clubId={club.id} checkIn={club.myCheckIn} onChanged={refresh} />
          <InviteLinkCard club={club} />
          <section className="rounded-card border-[1.5px] border-dashed border-line bg-card p-6 text-muted">
            สถานะวันนี้ของ Club, Activity และ Chat จะมาในสัปดาห์ที่ 2–4
          </section>
        </>
      )}
    </ClubLoader>
  );
}
