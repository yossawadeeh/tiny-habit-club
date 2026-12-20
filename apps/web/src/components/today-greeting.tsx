import { type ReactNode } from "react";
import { Decor } from "@/components/decor";
import { formatThaiDate, parseAppDate, thaiWeekdayName } from "@/lib/thai-date";

export interface TodayGreetingProps {
  /** The server's today, "YYYY-MM-DD" (BR-T); undefined while loading. */
  today: string | undefined;
  name: string | undefined;
  /** A line under the greeting, e.g. how many clubs are left to check in today. */
  children?: ReactNode;
}

/**
 * Home heading (Look D home.dc.html): "พ. 25 พ.ย. 2569" over "สวัสดีวันพุธ มายด์ 👋".
 * A flower and a leaf turn and sway at the right (task 064, PRD 7.1 M15), clear of the words.
 */
export function TodayGreeting({ today, name, children }: TodayGreetingProps) {
  const day = today ? parseAppDate(today) : null;
  return (
    <div className="relative flex flex-col gap-1.5">
      <Decor emoji="🌸" motion="bloom" className="top-0 right-1 text-2xl md:right-4 md:text-5xl" />
      <Decor
        emoji="🍃"
        motion="sway"
        offset={3}
        className="top-3 right-24 hidden text-3xl md:block"
      />
      <span className="min-h-[1lh] text-[15px] text-muted">{day ? formatThaiDate(day) : null}</span>
      <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
        สวัสดี{day ? `วัน${thaiWeekdayName(day)}` : ""} {name} 👋
      </h1>
      {children}
    </div>
  );
}
