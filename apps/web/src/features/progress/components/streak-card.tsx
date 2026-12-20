import { Bump } from "@/components/bump";
import { cn } from "@/lib/utils";
import { periodUnit, progressPercent, thisPeriod } from "@/lib/progress";
import type { ClubProgress } from "../api/progress-api";
import { memberName } from "../utils/member-name";

export interface StreakCardProps {
  progress: ClubProgress;
  className?: string;
}

/**
 * "🔥 Streak" (US-7.2 AC1, AC2, AC5, Look D club.dc.html): my current and
 * longest streak, my count this period and the club's longest streak among
 * current members.
 */
export function StreakCard({ progress, className }: StreakCardProps) {
  const mine = progress.members.find((m) => m.member.isMe)?.progress;
  if (!mine) return null;
  const unit = periodUnit(mine.streak.goalType);
  const best = progress.longestStreak;
  return (
    <section
      aria-labelledby="streak-card-title"
      className={cn(
        // From 1200px the card is 340px tall ([C #72]): a 30-character name and a 3-digit
        // streak wrap to 3 lines, so the gaps and the box below are 2-4px tighter there.
        "flex flex-col gap-3 rounded-card bg-ink-strong p-[22px] text-white min-[1200px]:gap-2.5",
        className,
      )}
    >
      <h2 id="streak-card-title" className="m-0 text-[15px] font-bold">
        🔥 Streak
      </h2>
      <span className="text-[52px] leading-none font-extrabold">
        <Bump value={mine.streak.current}>{mine.streak.current}</Bump>{" "}
        <span className="text-lg font-medium text-on-dark-muted">{unit}</span>
      </span>
      <span className="text-sm text-on-dark-muted">
        ถึงเป้าติดกัน · ยาวสุด {mine.streak.longest} {unit}
      </span>
      <span className="text-note text-on-dark-muted">{thisPeriod(mine.goalType)}ของฉัน</span>
      <div className="rounded-full bg-ink-raised p-[5px]">
        <div
          className="min-w-fit rounded-full bg-apricot px-3 py-1.5 text-center text-note font-bold whitespace-nowrap text-ink-strong transition-[width] duration-[600ms] ease-bar"
          style={{ width: `${String(Math.max(progressPercent(mine.count, mine.target), 1))}%` }}
        >
          <Bump value={mine.count}>{mine.count}</Bump> / {mine.target} ครั้ง
        </div>
      </div>
      {best ? (
        <div className="mt-auto flex items-center gap-2.5 rounded-[18px] bg-sage px-3.5 py-3 min-[1200px]:py-2.5">
          <span aria-hidden="true" className="text-[26px]">
            😎
          </span>
          <div className="flex flex-col">
            <span className="text-xs">ยาวที่สุดใน Club</span>
            <b className="text-base">
              {memberName(best.member)} · {best.longest} {periodUnit(best.goalType)}
            </b>
          </div>
        </div>
      ) : (
        <div className="mt-auto flex items-center gap-2.5 rounded-input bg-ink-raised px-3.5 py-3 min-[1200px]:py-2.5">
          <span aria-hidden="true" className="text-2xl">
            🌱
          </span>
          <div className="flex flex-col">
            <span className="text-xs text-on-dark-muted">ยาวที่สุดใน Club</span>
            <b className="text-sm leading-normal">ยังไม่มีใครทำ Streak ได้ เริ่มเป็นคนแรกเลย!</b>
          </div>
        </div>
      )}
    </section>
  );
}
