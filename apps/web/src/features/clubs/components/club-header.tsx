import { Link } from "react-router-dom";
import { buttonVariants } from "@/components/button";
import type { Club } from "../api/clubs-api";
import { goalLabel } from "../utils/goal";
import { ClubMemberMenu } from "./club-member-menu";
import { PendingGoalBanner } from "./pending-goal-banner";

export interface ClubHeaderProps {
  club: Club;
}

/** Top of the club page: name, goal, pending-goal bar, settings for the owner, "⋯" for members. */
export function ClubHeader({ club }: ClubHeaderProps) {
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-1">
          <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[34px]">
            {club.emoji} {club.name}
          </h1>
          <span className="text-sm text-muted-strong">
            🎯 {goalLabel(club.goal)} · 👥 {club.memberCount}/{club.maxMembers}
          </span>
        </div>
        {club.role === "owner" ? (
          <Link
            to={`/clubs/${club.id}/settings`}
            className={buttonVariants({ intent: "secondary", size: "sm" })}
          >
            ⚙️ ตั้งค่า Club
          </Link>
        ) : (
          <ClubMemberMenu clubId={club.id} />
        )}
      </div>
      {club.description ? (
        <p className="m-0 leading-relaxed text-ink-strong">{club.description}</p>
      ) : null}
      {club.pendingGoal ? <PendingGoalBanner pending={club.pendingGoal} /> : null}
    </div>
  );
}
