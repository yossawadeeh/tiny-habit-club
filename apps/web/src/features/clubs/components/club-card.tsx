import { type ReactNode } from "react";
import { Link } from "react-router-dom";
import { buttonVariants } from "@/components/button";
import type { Club } from "../api/clubs-api";
import { goalLabel } from "../utils/goal";

export interface ClubCardProps {
  club: Club;
  /** The check-in control, passed in by the page (features don't import each other). */
  action?: ReactNode;
}

/**
 * Home card (Look D DailyHome). Today's status, progress, streak and the
 * check-in button arrive with F6/F7 in week 2 (US-3.3 AC1–AC3).
 */
export function ClubCard({ club, action }: ClubCardProps) {
  return (
    <section className="flex flex-col gap-[18px] rounded-card border-[1.5px] border-dashed border-line bg-card p-5">
      <div className="flex items-center gap-3.5">
        <span
          aria-hidden="true"
          className="flex size-[52px] shrink-0 items-center justify-center rounded-input bg-subtle text-[26px]"
        >
          {club.emoji}
        </span>
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <h2 className="m-0 truncate text-lg font-extrabold">
            <Link to={`/clubs/${club.id}`} className="text-ink no-underline hover:text-ink">
              <span className="sr-only">{club.emoji} </span>
              {club.name}
            </Link>
          </h2>
          <span className="text-[13px] text-muted-strong">🎯 {goalLabel(club.goal)}</span>
        </div>
      </div>
      <div className="flex flex-wrap gap-2 text-[13px] font-semibold">
        <span className="rounded-full bg-subtle px-2.5 py-[5px]">
          👥 สมาชิก {club.memberCount}/{club.maxMembers}
        </span>
        {club.role === "owner" ? (
          <span className="rounded-full bg-subtle px-2.5 py-[5px]">👑 เจ้าของ</span>
        ) : null}
      </div>
      <div className="mt-auto flex flex-col gap-2">
        {action}
        <Link
          to={`/clubs/${club.id}`}
          className={buttonVariants({ intent: "secondary", block: true })}
        >
          ดู Club
        </Link>
      </div>
    </section>
  );
}
