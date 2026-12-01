import { NavLink } from "react-router-dom";
import { cn } from "@/lib/utils";
import { useMyClubs } from "../api/use-clubs";

/** "CLUB ของฉัน" list in the desktop sidebar (PRD 6.1). */
export function ClubNav() {
  const clubs = useMyClubs();
  if (!clubs.data) return null;
  if (clubs.data.clubs.length === 0) {
    return <span className="px-3 text-[13px] text-muted">ยังไม่มี Club</span>;
  }
  return (
    <>
      {clubs.data.clubs.map((club) => (
        <NavLink
          key={club.id}
          to={`/clubs/${club.id}`}
          className={({ isActive }) =>
            cn(
              "flex min-h-touch items-center gap-2 truncate rounded-[14px] px-3 py-2.5 text-[15px] text-ink-strong no-underline hover:bg-subtle hover:text-ink-strong",
              isActive && "bg-brand-soft font-bold",
            )
          }
        >
          <span aria-hidden="true">{club.emoji}</span>
          <span className="truncate">{club.name}</span>
        </NavLink>
      ))}
    </>
  );
}
