import { type ReactNode } from "react";
import { Link } from "react-router-dom";
import { Button, buttonVariants } from "@/components/button";
import { Decor } from "@/components/decor";
import { CardSkeleton } from "@/components/skeleton";
import { toApiError } from "@/service/api-error";
import type { Club } from "../api/clubs-api";
import { useMyClubs } from "../api/use-clubs";
import { ClubCard } from "./club-card";

export interface ClubListProps {
  /** Per-club action (the check-in control), supplied by the page. */
  renderAction?: (club: Club) => ReactNode;
}

/** Cards rise in one after another (M14); from the sixth on they come together, so a long list never waits. */
const STAGGER_MS = 80;
const MAX_STAGGERED = 5;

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
      <section className="relative flex flex-col items-start gap-3 overflow-hidden rounded-card bg-sun p-8">
        <Decor emoji="🌱" motion="sway" className="relative inline-block text-5xl" />
        <h2 className="m-0 text-2xl font-extrabold">เริ่ม Habit แรกของคุณ</h2>
        <p className="m-0 max-w-md leading-relaxed text-warn-ink">
          สร้าง Club แล้วชวนแฟนหรือเพื่อนมาทำด้วยกัน
        </p>
        <Link to="/clubs/new" className={buttonVariants({ intent: "primary" })}>
          <span aria-hidden="true">🚀 </span>สร้าง Club แรก
        </Link>
        <Decor
          emoji="🌸"
          motion="bloom"
          offset={4}
          className="-right-4 -bottom-5 text-[80px] opacity-90"
        />
        <Decor
          emoji="🌼"
          motion="bloom"
          offset={10}
          reverse
          className="top-6 right-28 hidden text-5xl md:block"
        />
        <Decor
          emoji="🍃"
          motion="sway"
          offset={2}
          className="right-36 bottom-8 hidden text-4xl md:block"
        />
      </section>
    );
  }
  return (
    <div className="grid grid-cols-[repeat(auto-fill,minmax(280px,1fr))] gap-[18px]">
      {clubs.data.clubs.map((club, i) => (
        <ClubCard
          key={club.id}
          club={club}
          action={renderAction?.(club)}
          enterDelayMs={Math.min(i, MAX_STAGGERED) * STAGGER_MS}
        />
      ))}
    </div>
  );
}
