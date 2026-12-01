import { type ReactNode } from "react";
import { Link } from "react-router-dom";
import { Button, buttonVariants } from "@/components/button";
import { Skeleton } from "@/components/skeleton";
import { toApiError } from "@/service/api-error";
import type { Club } from "../api/clubs-api";
import { useClub } from "../api/use-clubs";

export interface ClubLoaderProps {
  clubId: string;
  children: (club: Club) => ReactNode;
}

/** Loads one club with loading / not-found / error states. */
export function ClubLoader({ clubId, children }: ClubLoaderProps) {
  const club = useClub(clubId);
  if (club.isPending) {
    return (
      <div aria-busy="true" aria-label="กำลังโหลด" className="flex flex-col gap-3">
        <Skeleton className="h-10 w-2/3" />
        <Skeleton className="h-5 w-1/3" />
        <Skeleton className="h-40 w-full" />
      </div>
    );
  }
  if (club.isError) {
    const err = toApiError(club.error);
    if (err.code === "CLUB_NOT_FOUND") {
      return (
        <section className="flex flex-col items-start gap-3 rounded-card bg-card p-6">
          <h1 className="m-0 text-2xl font-extrabold">ไม่พบ Club นี้</h1>
          <p className="m-0 text-muted">{err.message}</p>
          <Link to="/home" className={buttonVariants({ intent: "secondary" })}>
            กลับหน้าแรก
          </Link>
        </section>
      );
    }
    return (
      <div role="alert" className="flex flex-col items-start gap-3 rounded-card bg-card p-6">
        <p className="m-0">โหลด Club ไม่สำเร็จ: {err.message}</p>
        <Button
          intent="secondary"
          onClick={() => {
            void club.refetch();
          }}
        >
          ลองใหม่
        </Button>
      </div>
    );
  }
  return <>{children(club.data)}</>;
}
