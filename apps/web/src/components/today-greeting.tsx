import { type ReactNode } from "react";
import { formatThaiDate, parseAppDate, thaiWeekdayName } from "@/lib/thai-date";

export interface TodayGreetingProps {
  /** The server's today, "YYYY-MM-DD" (BR-T); undefined while loading. */
  today: string | undefined;
  name: string | undefined;
  /** A line under the greeting, e.g. how many clubs are left to check in today. */
  children?: ReactNode;
}

/** Home heading (Look D home.dc.html): "พ. 25 พ.ย. 2569" over "สวัสดีวันพุธ มายด์ 👋". */
export function TodayGreeting({ today, name, children }: TodayGreetingProps) {
  const day = today ? parseAppDate(today) : null;
  return (
    <div className="flex flex-col gap-1.5">
      <span className="min-h-[1lh] text-[15px] text-muted">{day ? formatThaiDate(day) : null}</span>
      <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
        สวัสดี{day ? `วัน${thaiWeekdayName(day)}` : ""} {name} 👋
      </h1>
      {children}
    </div>
  );
}
