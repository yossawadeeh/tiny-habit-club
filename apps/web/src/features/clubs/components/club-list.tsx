import { type ReactNode } from "react";
import { Link } from "react-router-dom";
import { Button, buttonVariants } from "@/components/button";
import { CardSkeleton } from "@/components/skeleton";
import { toApiError } from "@/service/api-error";
import type { Club } from "../api/clubs-api";
import { useMyClubs } from "../api/use-clubs";
import { ClubCard } from "./club-card";

export interface ClubListProps {
  /** Per-club action (the check-in control), supplied by the page. */
  renderAction?: (club: Club) => ReactNode;
}

/** Home grid of my clubs with loading / empty / error states (PRD 6.2). */
export function ClubList({ renderAction }: ClubListProps) {
  const clubs = useMyClubs();

  if (clubs.isPending) {
    return (
      <div
        aria-busy="true"
        aria-label="กำลังโหลด Club"
        className="grid grid-cols-[repeat(auto-fit,minmax(280px,1fr))] gap-[18px]"
      >
        <CardSkeleton />
        <CardSkeleton />
        <CardSkeleton />
      </div>
    );
  }
  if (clubs.isError) {
    return (
      <div role="alert" className="flex flex-col items-start gap-3 rounded-card bg-card p-6">
        <p className="m-0">โหลดรายการ Club ไม่สำเร็จ: {toApiError(clubs.error).message}</p>
        <Button
          intent="secondary"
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
    return (
      <section className="flex flex-col items-start gap-3 rounded-card bg-sun p-8">
        <span aria-hidden="true" className="text-5xl">
          🌱
        </span>
        <h2 className="m-0 text-2xl font-extrabold">เริ่ม Habit แรกของคุณ</h2>
        <p className="m-0 max-w-md leading-relaxed text-warn-ink">
          สร้าง Club แล้วชวนแฟนหรือเพื่อนมาทำด้วยกัน
        </p>
        <Link to="/clubs/new" className={buttonVariants({ intent: "primary" })}>
          <span aria-hidden="true">🚀 </span>สร้าง Club แรก
        </Link>
      </section>
    );
  }
  return (
    <div className="grid grid-cols-[repeat(auto-fill,minmax(280px,1fr))] gap-[18px]">
      {clubs.data.clubs.map((club) => (
        <ClubCard key={club.id} club={club} action={renderAction?.(club)} />
      ))}
    </div>
  );
}
