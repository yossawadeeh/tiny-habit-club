import { type ReactNode } from "react";
import { Link } from "react-router-dom";
import { useToast } from "@/components/toast";
import type { Club } from "../api/clubs-api";
import { goalLabel } from "../utils/goal";
import { inviteUrl } from "../utils/invite";
import { ClubMemberMenu } from "./club-member-menu";
import { PendingGoalBanner } from "./pending-goal-banner";

export interface ClubHeaderProps {
  club: Club;
  /** The line above the name: "สวัสดีวันพุธ มายด์ 👋 · พ. 25 พ.ย. 2569". */
  greeting?: ReactNode;
  /** The check-in button or "✅ ทำแล้ว" chip; the page brings it from the check-ins feature. */
  checkIn?: ReactNode;
}

const ICON =
  "flex size-12 shrink-0 items-center justify-center rounded-full border border-line bg-card text-xl hover:bg-subtle";

/**
 * Top of the club page (Look D club.dc.html "Header (Layout A)"): greeting,
 * name, goal and members chips; on the right check-in, copy the invite link,
 * and settings for the owner or "⋯" for members.
 */
export function ClubHeader({ club, greeting, checkIn }: ClubHeaderProps) {
  const toast = useToast();
  const chip = "rounded-full border border-line bg-card px-2.5 py-[3px]";
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-1.5">
          {greeting ? <span className="text-[15px] text-muted">{greeting}</span> : null}
          <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
            {club.emoji} {club.name}
          </h1>
          {club.description ? (
            <p className="m-0 font-bold break-words text-ink-strong italic">“{club.description}”</p>
          ) : null}
          <div className="flex flex-wrap gap-1.5 text-note">
            <span className={chip}>🎯 {goalLabel(club.goal)}</span>
            <span className={chip}>
              👥 {club.memberCount}/{club.maxMembers}
            </span>
          </div>
        </div>
        <div className="flex items-center gap-2.5 max-md:ml-auto">
          {checkIn}
          <button
            type="button"
            aria-label="คัดลอก Invite Link"
            className={ICON}
            onClick={() => {
              navigator.clipboard.writeText(inviteUrl(club.inviteToken)).then(
                () => {
                  toast.show("คัดลอกลิงก์แล้ว");
                },
                () => {
                  toast.show("คัดลอกไม่สำเร็จ ลองคัดลอกจากการ์ด Invite Link", "error");
                },
              );
            }}
          >
            🔗
          </button>
          {club.role === "owner" ? (
            <Link to={`/clubs/${club.id}/settings`} aria-label="ตั้งค่า Club" className={ICON}>
              ⚙️
            </Link>
          ) : (
            <ClubMemberMenu club={club} />
          )}
        </div>
      </div>
      {club.pendingGoal ? <PendingGoalBanner pending={club.pendingGoal} /> : null}
    </div>
  );
}
