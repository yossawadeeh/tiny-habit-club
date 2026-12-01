import { useParams } from "react-router-dom";
import { ClubHeader, ClubLoader, InviteLinkCard } from "@/features/clubs";

/** Club page. Today's status, activity and chat arrive in weeks 2–4. */
export function ClubPage() {
  const { clubId = "" } = useParams();
  return (
    <ClubLoader clubId={clubId}>
      {(club) => (
        <>
          <ClubHeader club={club} />
          <InviteLinkCard club={club} />
          <section className="rounded-card border-[1.5px] border-dashed border-line bg-card p-6 text-muted">
            สถานะวันนี้, Check-in, Activity และ Chat จะมาในสัปดาห์ที่ 2–4
          </section>
        </>
      )}
    </ClubLoader>
  );
}
