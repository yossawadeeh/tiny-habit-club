import { Avatar } from "@/components/avatar";
import { Bump } from "@/components/bump";
import { useJustOnline, type ClubPresence } from "@/hooks/use-club-presence";
import { useJustBecame } from "@/hooks/use-just-became";
import { useNow } from "@/hooks/use-now";
import { cn } from "@/lib/utils";
import { BADGES, periodUnit, progressPercent, thisPeriod } from "@/lib/progress";
import type { PeriodProgress } from "@/types/progress";
import type { ClubProgress, MemberSummary } from "../api/progress-api";
import { memberName } from "../utils/member-name";
import { PresenceLabel } from "./presence-label";

export interface GoalBoxProps {
  progress: ClubProgress;
  /** A friend's row opens their calendar ([C #34]); my own calendar is on the page. */
  onOpenMember?: (member: MemberSummary, progress: PeriodProgress) => void;
  /** Who is online (task 042): a dot and "🟢 ออนไลน์" / "ออนไลน์ล่าสุด …" by each name. */
  presence?: ClubPresence;
  /**
   * In the page's grid from 1200px (Layout D, [C #65]): the box takes its
   * row's fixed height and the rows scroll under the title. Below 1200px the
   * list keeps its own 300px box.
   */
  fill?: boolean;
  className?: string;
}

function barColor(p: PeriodProgress): string {
  if (p.reached) return "bg-success";
  if (p.badge === "at_risk" || p.badge === "failed") return "bg-danger";
  return "bg-brand";
}

/**
 * A member's badge (🎉 ถึงเป้าแล้ว, ⚠️, ❌); the 🎉 pops when the goal is reached
 * just now, not when the page opens already reached (PRD 7.1 M4). Always
 * rendered, even with no badge, so it sees the moment the badge appears.
 */
function MemberBadge({
  badge,
  reached,
}: {
  badge: { emoji: string; label: string } | null;
  reached: boolean;
}) {
  const pops = useJustBecame(reached);
  if (!badge) return null;
  return (
    <>
      <span aria-hidden="true" className={pops ? "inline-block animate-pop" : undefined}>
        {badge.emoji}{" "}
      </span>
      <span className="sr-only">{badge.label} </span>
    </>
  );
}

/**
 * "🎯 เป้าของรอบนี้" (US-7.1 AC2, Look D club.dc.html): the days left, how many
 * reached it, then one row per member, most check-ins missing first
 * ([C #33]). Scrolls inside the box for 30 members (AC5). Each name says
 * whether they are online or when they last were (US-11.1 AC2, AC5).
 */
export function GoalBox({
  progress,
  onOpenMember,
  presence,
  fill = false,
  className,
}: GoalBoxProps) {
  const now = useNow();
  const justOnline = useJustOnline(presence);
  const { goal } = progress;
  const period = thisPeriod(goal.type);
  const notStarted = progress.members.filter((m) => m.progress.badge === "not_started").length;
  // [C #65]: the target ("อย่างน้อย 3 ครั้ง", "ทุกวัน") is in the 🎯 chip under the
  // club's name; the header keeps only the days left, and a day has none ([C #46]).
  const daysLeft = goal.type === "daily" ? null : `เหลือ ${String(progress.daysLeft)} วัน`;
  return (
    <section
      aria-labelledby="goal-box-title"
      className={cn(
        "flex flex-col gap-3 rounded-card border-[1.5px] border-dashed border-line bg-card p-[22px]",
        fill && "min-[1200px]:h-full min-[1200px]:min-h-0 min-[1200px]:overflow-hidden",
        className,
      )}
    >
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 id="goal-box-title" className="m-0 text-[15px] font-bold">
          🎯 เป้า{period}
        </h2>
        {daysLeft ? <span className="text-xs text-muted">{daysLeft}</span> : null}
      </div>
      <div className="flex flex-wrap items-center gap-2.5 rounded-[14px] bg-subtle px-3 py-2.5">
        <span className="text-[22px] font-extrabold">
          <Bump value={progress.reachedCount}>{progress.reachedCount}</Bump>/{progress.memberCount}
        </span>
        <span className="text-note font-semibold">คนถึงเป้าแล้ว</span>
        {notStarted > 0 ? (
          <span className="ml-auto rounded-full bg-warn-soft px-2.5 py-[3px] text-xs font-bold text-warn-ink">
            👀 {notStarted} คนยังไม่เริ่ม
          </span>
        ) : null}
      </div>
      <ul
        aria-label={`ความคืบหน้า${period}ของสมาชิก`}
        // Focusable so keyboard users can scroll 30 rows (Safari doesn't focus scroll boxes).
        // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex
        tabIndex={0}
        className={cn(
          "m-0 flex max-h-[300px] list-none flex-col gap-2.5 overflow-y-auto p-0 pr-1.5",
          fill && "min-[1200px]:max-h-none min-[1200px]:min-h-0 min-[1200px]:flex-1",
        )}
      >
        {progress.members.map(({ member, progress: p }) => {
          const badge = p.badge ? BADGES[p.badge] : null;
          const seen = presence?.members.get(member.id);
          const row = (
            <>
              <Avatar
                name={member.displayName}
                src={member.avatarUrl}
                size="sm"
                online={seen?.online === true}
                justOnline={justOnline.has(member.id)}
              />
              <span className="flex min-w-0 flex-1 flex-col gap-[5px]">
                <span className="flex items-baseline justify-between gap-1.5">
                  {/* The label wraps under the name when a phone has no room for both. */}
                  <span className="flex min-w-0 flex-wrap items-baseline gap-x-1.5">
                    <span className="truncate text-sm font-bold">{memberName(member)}</span>
                    {seen ? <PresenceLabel presence={seen} now={now} /> : null}
                  </span>
                  <span className="text-note font-extrabold whitespace-nowrap">
                    <MemberBadge badge={badge} reached={p.reached} />
                    {member.isMe ? <Bump value={p.count}>{p.count}</Bump> : p.count}/{p.target}
                  </span>
                </span>
                <span
                  aria-hidden="true"
                  className="block h-2 overflow-hidden rounded-full bg-line-soft"
                >
                  <span
                    className={cn(
                      "block h-2 rounded-full transition-[width,background-color] duration-[600ms] ease-bar",
                      barColor(p),
                    )}
                    style={{ width: `${String(progressPercent(p.count, p.target))}%` }}
                  />
                </span>
              </span>
              <span className="min-w-10 text-right text-xs font-bold whitespace-nowrap text-muted">
                <span aria-hidden="true">
                  🔥{" "}
                  {member.isMe ? (
                    <Bump value={p.streak.current}>{p.streak.current}</Bump>
                  ) : (
                    p.streak.current
                  )}
                </span>
                <span className="sr-only">
                  Streak {p.streak.current} {periodUnit(p.streak.goalType)}
                </span>
              </span>
            </>
          );
          if (member.isMe || !onOpenMember) {
            return (
              <li key={member.id} className="flex items-center gap-3">
                {row}
              </li>
            );
          }
          return (
            <li key={member.id}>
              <button
                type="button"
                aria-haspopup="dialog"
                onClick={() => {
                  onOpenMember(member, p);
                }}
                className="flex min-h-touch w-full items-center gap-3 rounded-[14px] text-left hover:bg-subtle focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ink"
              >
                {row}
                <span aria-hidden="true" className="text-muted">
                  ›
                </span>
                <span className="sr-only">ดูปฏิทิน</span>
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
