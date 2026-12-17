import { useRef, useState } from "react";
import { Avatar } from "@/components/avatar";
import { Button } from "@/components/button";
import { Skeleton } from "@/components/skeleton";
import { formatThaiDate, parseAppDate } from "@/lib/thai-date";
import { toApiError } from "@/service/api-error";
import type { Club, Member } from "../api/clubs-api";
import { useMembers } from "../api/use-clubs";
import { RemoveMemberDialog } from "./remove-member-dialog";

export interface ClubMembersProps {
  club: Club;
}

/** "👥 สมาชิก X/30" in the owner's settings (Look D club-settings.dc.html, US-5.2). */
export function ClubMembers({ club }: ClubMembersProps) {
  const members = useMembers(club.id);
  const [removing, setRemoving] = useState<Member | null>(null);
  const titleRef = useRef<HTMLHeadingElement>(null);

  return (
    <section
      aria-labelledby="club-members-title"
      className="flex flex-col gap-3 rounded-card border-[1.5px] border-dashed border-line bg-card p-6"
    >
      <h2
        id="club-members-title"
        ref={titleRef}
        tabIndex={-1}
        className="m-0 text-lg font-extrabold outline-none"
      >
        👥 สมาชิก{" "}
        <span className="text-sm font-semibold text-muted">
          {club.memberCount}/{club.maxMembers}
        </span>
      </h2>
      {members.isPending ? (
        <div aria-busy="true" aria-label="กำลังโหลด" className="flex flex-col gap-2">
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
        </div>
      ) : members.isError ? (
        <div role="alert" className="flex flex-wrap items-center gap-3 text-sm">
          <span>โหลดรายชื่อไม่สำเร็จ: {toApiError(members.error).message}</span>
          <Button
            intent="secondary"
            size="sm"
            onClick={() => {
              void members.refetch();
            }}
          >
            ลองใหม่
          </Button>
        </div>
      ) : (
        <ul className="m-0 flex list-none flex-col p-0">
          {members.data.map((m) => (
            <li key={m.id} className="flex items-center gap-3 py-1.5">
              <Avatar name={m.displayName} src={m.avatarUrl} />
              <div className="flex min-w-0 flex-1 flex-col">
                <span className="truncate text-[15px] font-bold">
                  {m.isMe ? `${m.displayName} (คุณ)` : m.displayName}
                </span>
                <span className="text-[13px] text-muted">
                  {m.role === "owner"
                    ? "👑 Owner"
                    : `เข้าร่วม ${formatThaiDate(parseAppDate(m.joinedOn))}`}
                </span>
              </div>
              {m.role === "owner" || m.isMe ? null : (
                <Button
                  intent="secondary"
                  className="border-0 bg-danger-soft text-danger-ink hover:bg-danger-soft hover:text-danger-deep"
                  size="sm"
                  aria-label={`ลบออก ${m.displayName}`}
                  onClick={() => {
                    setRemoving(m);
                  }}
                >
                  ลบออก
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}
      {removing ? (
        <RemoveMemberDialog
          clubId={club.id}
          member={removing}
          onClose={() => {
            setRemoving(null);
            // The dialog hands focus back to the row's "ลบออก". If that row is
            // gone (removed, or MEMBER_NOT_FOUND and the list reloaded), keep
            // focus in the section instead of losing it to the page.
            window.setTimeout(() => {
              const active = document.activeElement;
              if (!active || active === document.body || !active.isConnected)
                titleRef.current?.focus();
            }, 0);
          }}
        />
      ) : null}
    </section>
  );
}
