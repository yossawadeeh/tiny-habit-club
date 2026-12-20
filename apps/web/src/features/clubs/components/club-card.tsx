import { type ReactNode } from "react";
import { Link } from "react-router-dom";
import { buttonVariants } from "@/components/button";
import { useEnter } from "@/hooks/use-enter";
import { useJustBecame } from "@/hooks/use-just-became";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { BADGES, periodUnit, progressPercent, thisPeriod } from "@/lib/progress";
import { formatThaiTime } from "@/lib/thai-date";
import { cn } from "@/lib/utils";
import type { PeriodProgress } from "@/types/progress";
import type { Club } from "../api/clubs-api";
import { goalLabel } from "../utils/goal";

export interface ClubCardProps {
  club: Club;
  /** The check-in control, passed in by the page (features don't import each other). */
  action?: ReactNode;
  /** Milliseconds before the card rises in (once, PRD 7.1 M14); leave out for no entrance. */
  enterDelayMs?: number;
  /**
   * A sample card (the create-club preview, [C #73]): the name and "ดู Club" are plain
   * text instead of links, so the card goes nowhere. The page also makes it inert.
   */
  preview?: boolean;
}

interface Status {
  text: string;
  tone: string;
}

/**
 * A daily club is "at risk" whenever today isn't done yet ([C #29]); on Home
 * that is just "วันนี้ยังไม่ทำ", so the warning is kept for weekly/monthly.
 */
function isAtRisk(p: PeriodProgress): boolean {
  return p.badge === "at_risk" && p.goalType !== "daily";
}

/** The chip beside "สัปดาห์นี้ของฉัน" (Look D home.dc.html); risk outranks done-today. */
function statusOf(p: PeriodProgress, checkedInAt: string | undefined): Status {
  if (isAtRisk(p)) {
    return {
      text: `${BADGES.at_risk.emoji} เสี่ยง · เหลือ ${String(p.daysLeft)} วัน`,
      tone: "bg-danger-soft text-danger-ink",
    };
  }
  if (p.badge === "failed") {
    return {
      text: `${BADGES.failed.emoji} ${BADGES.failed.label}`,
      tone: "bg-danger-soft text-danger-ink",
    };
  }
  if (p.checkedInToday) {
    return {
      text: checkedInAt ? `✓ ทำแล้ว เมื่อ ${formatThaiTime(new Date(checkedInAt))}` : "✓ วันนี้ทำแล้ว",
      tone: "bg-success-soft text-success-ink",
    };
  }
  if (p.reached) {
    return {
      text: `${BADGES.reached.emoji} ${BADGES.reached.label}`,
      tone: "bg-success-soft text-success-ink",
    };
  }
  return { text: "วันนี้ยังไม่ทำ", tone: "bg-card text-danger-ink" };
}

/**
 * Home card (Look D home.dc.html, US-3.3 AC1): goal, my progress this period
 * with its status, my streak with its unit, and how many checked in today.
 * Clubs still to check in today stand out in yellow, unless at risk or
 * already failed (white, as the mockup's at-risk card).
 */
export function ClubCard({ club, action, enterDelayMs, preview = false }: ClubCardProps) {
  const enter = useEnter(enterDelayMs, enterDelayMs !== undefined);
  const reduced = useReducedMotion();
  const p = club.myProgress;
  // M4 (PRD 7.1): the 🎉 chip pops and the bar turns green when the goal is reached just now.
  const justReached = useJustBecame(p?.reached === true);
  const highlight = p ? !p.checkedInToday && !isAtRisk(p) && p.badge !== "failed" : false;
  const status = p ? statusOf(p, club.myCheckIn?.createdAt) : null;
  return (
    <section
      style={enter.style}
      className={cn(
        "flex flex-col gap-[18px] rounded-card p-5",
        highlight ? "bg-sun" : "border-[1.5px] border-dashed border-line bg-card",
        enterDelayMs !== undefined && "hover-lift",
        enter.className,
      )}
    >
      <div className="flex items-center gap-3.5">
        <span
          aria-hidden="true"
          className={cn(
            "flex size-[52px] shrink-0 items-center justify-center rounded-input text-[26px]",
            highlight ? "bg-card" : "bg-subtle",
          )}
        >
          {club.emoji}
        </span>
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <h2 className="m-0 truncate text-lg font-extrabold">
            {preview ? (
              <span className="text-ink">
                <span className="sr-only">{club.emoji} </span>
                {club.name}
              </span>
            ) : (
              <Link to={`/clubs/${club.id}`} className="text-ink no-underline hover:text-ink">
                <span className="sr-only">{club.emoji} </span>
                {club.name}
              </Link>
            )}
          </h2>
          <span className="text-note text-muted-strong">🎯 {goalLabel(club.goal)}</span>
        </div>
      </div>
      {p && status ? (
        <div className="flex flex-col gap-2">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <span className="text-note font-semibold text-muted-strong">
              {thisPeriod(p.goalType)}ของฉัน
            </span>
            <span
              className={cn(
                "rounded-full px-2.5 py-[3px] text-xs font-bold",
                status.tone,
                justReached && "animate-pop",
              )}
            >
              {status.text}
            </span>
          </div>
          <span className="text-[34px] leading-none font-extrabold">
            {p.count}/{p.target}{" "}
            <span className="text-[15px] font-semibold text-muted-strong">ครั้ง</span>
          </span>
          <div
            aria-hidden="true"
            className={cn(
              "h-2.5 overflow-hidden rounded-full",
              highlight ? "bg-sun-strong" : "bg-line-soft",
            )}
          >
            <div
              className={cn(
                "h-2.5 rounded-full transition-[width,background-color] duration-[600ms] ease-bar",
                p.reached
                  ? "bg-success"
                  : isAtRisk(p) || p.badge === "failed"
                    ? "bg-danger"
                    : "bg-brand",
              )}
              style={{ width: `${String(progressPercent(p.count, p.target))}%` }}
            />
          </div>
        </div>
      ) : null}
      <div className="flex flex-wrap gap-2 text-note font-semibold">
        {p ? (
          <span
            className={cn("rounded-full px-2.5 py-[5px]", highlight ? "bg-sun-soft" : "bg-subtle")}
          >
            <span
              aria-hidden="true"
              className={cn("inline-block", !reduced && p.streak.current > 0 && "animate-flicker")}
            >
              🔥
            </span>{" "}
            Streak {p.streak.current} {periodUnit(p.streak.goalType)}
          </span>
        ) : null}
        {club.checkedInCount !== undefined ? (
          <span
            className={cn("rounded-full px-2.5 py-[5px]", highlight ? "bg-sun-soft" : "bg-subtle")}
          >
            👥 วันนี้ทำแล้ว {club.checkedInCount}/{club.memberCount} คน
          </span>
        ) : (
          <span className="rounded-full bg-subtle px-2.5 py-[5px]">
            👥 สมาชิก {club.memberCount}/{club.maxMembers}
          </span>
        )}
        {club.role === "owner" ? (
          <span
            className={cn("rounded-full px-2.5 py-[5px]", highlight ? "bg-sun-soft" : "bg-subtle")}
          >
            👑 เจ้าของ
          </span>
        ) : null}
      </div>
      <div className="mt-auto flex flex-col gap-2">
        {action}
        {preview ? (
          <span className={buttonVariants({ intent: "secondary", block: true })}>ดู Club</span>
        ) : (
          <Link
            to={`/clubs/${club.id}`}
            className={buttonVariants({ intent: "secondary", block: true })}
          >
            ดู Club
          </Link>
        )}
      </div>
    </section>
  );
}
