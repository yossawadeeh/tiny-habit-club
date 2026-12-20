import { periodUnit } from "@/lib/progress";
import { cn } from "@/lib/utils";
import type { CheckIn } from "@/types/check-in";
import type { PeriodProgress } from "@/types/progress";
import type { BackdateEntry } from "./history-calendar";
import { MemberCalendar } from "./member-calendar";

export interface MyCalendarCardProps {
  clubId: string;
  myId: string;
  myProgress: PeriodProgress;
  onCancelCheckIn?: (checkIn: CheckIn, yesterday: boolean) => void;
  onEditCheckIn?: (checkIn: CheckIn) => void;
  openToday?: number;
  backdate?: BackdateEntry;
  className?: string;
  onCheckInToday?: () => void;
}

/** "📅 ปฏิทินของฉัน" (US-7.2 AC3, Look D club.dc.html): my month with my current streak. */
export function MyCalendarCard({
  clubId,
  myId,
  myProgress,
  onCancelCheckIn,
  onEditCheckIn,
  openToday,
  backdate,
  className,
  onCheckInToday,
}: MyCalendarCardProps) {
  const { streak } = myProgress;
  return (
    <section
      aria-labelledby="my-calendar-title"
      className={cn(
        "flex flex-col gap-2.5 rounded-card border-[1.5px] border-dashed border-line bg-card p-[22px] md:max-[1199px]:col-span-full",
        className,
      )}
    >
      <div className="flex items-center justify-between gap-2">
        <h2 id="my-calendar-title" className="m-0 text-[15px] font-bold">
          📅 ปฏิทินของฉัน
        </h2>
        <span className="rounded-full bg-brand-soft px-2.5 py-1 text-xs font-bold text-brand-deep">
          <span aria-hidden="true">🔥 </span>
          <span className="sr-only">Streak </span>
          {streak.current} {periodUnit(streak.goalType)}
        </span>
      </div>
      <MemberCalendar
        clubId={clubId}
        memberId={myId}
        onCancelCheckIn={onCancelCheckIn}
        onEditCheckIn={onEditCheckIn}
        openToday={openToday}
        backdate={backdate}
        onCheckInToday={onCheckInToday}
      />
    </section>
  );
}
