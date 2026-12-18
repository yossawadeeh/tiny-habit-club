import { NavLink } from "react-router-dom";
import { Button } from "@/components/button";
import { Skeleton } from "@/components/skeleton";
import { NAV_LABEL } from "@/lib/nav-label";
import { cn } from "@/lib/utils";
import { useMyClubs } from "../api/use-clubs";

/** "CLUB ของฉัน" list in the desktop sidebar (PRD 6.1) with loading and error states (PRD 6.2). */
export function ClubNav() {
  const clubs = useMyClubs();
  if (clubs.isPending) {
    return (
      <div aria-busy="true" aria-label="กำลังโหลดรายการ Club" className="flex flex-col gap-1.5">
        <Skeleton className="h-11 w-full rounded-[14px]" />
        <Skeleton className="h-11 w-full rounded-[14px]" />
      </div>
    );
  }
  if (!clubs.data) {
    return (
      <div role="alert" className="flex flex-col items-start gap-1.5 px-3 text-note text-muted">
        <span className={NAV_LABEL}>โหลดรายการ Club ไม่สำเร็จ</span>
        <Button
          intent="secondary"
          size="sm"
          className="max-[1199px]:px-1"
          onClick={() => {
            void clubs.refetch();
          }}
        >
          ลองใหม่
        </Button>
      </div>
    );
  }
  if (clubs.data.clubs.length === 0) {
    return <span className={cn("px-3 text-note text-muted", NAV_LABEL)}>ยังไม่มี Club</span>;
  }
  return (
    <>
      {clubs.data.clubs.map((club) => (
        <NavLink
          key={club.id}
          to={`/clubs/${club.id}`}
          className={({ isActive }) =>
            cn(
              "flex min-h-touch items-center gap-2 truncate rounded-[14px] px-3 py-2.5 text-[15px] text-ink-strong no-underline hover:bg-subtle hover:text-ink-strong max-[1199px]:justify-center max-[1199px]:px-0",
              isActive && "bg-brand-soft font-bold",
            )
          }
        >
          <span aria-hidden="true">{club.emoji}</span>
          <span className={cn("truncate", NAV_LABEL)}>{club.name}</span>
        </NavLink>
      ))}
    </>
  );
}
