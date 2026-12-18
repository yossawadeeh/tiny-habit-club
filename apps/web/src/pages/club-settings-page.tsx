import { Link, useParams } from "react-router-dom";
import { ClubLoader, ClubSettings } from "@/features/clubs";

/** Look D: docs/product/mockups/club-settings.dc.html (owner only, US-3.2). */
export function ClubSettingsPage() {
  const { clubId = "" } = useParams();
  return (
    <ClubLoader clubId={clubId}>
      {(club) => (
        <>
          <div className="flex flex-col gap-1.5">
            <Link
              to={`/clubs/${club.id}`}
              className="-my-1.5 flex min-h-touch items-center text-[15px] font-bold text-ink no-underline"
            >
              ‹ {club.emoji} {club.name}
            </Link>
            <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
              ⚙️ ตั้งค่า Club
            </h1>
          </div>
          {club.role === "owner" ? (
            <ClubSettings club={club} />
          ) : (
            <p role="alert" className="m-0 rounded-card bg-card p-6">
              เฉพาะเจ้าของ Club เท่านั้นที่แก้ไขการตั้งค่าได้
            </p>
          )}
        </>
      )}
    </ClubLoader>
  );
}
