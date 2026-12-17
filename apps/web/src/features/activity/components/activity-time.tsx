import { formatRelativeThai, formatThaiDate, formatThaiTime } from "@/lib/thai-date";

/** When an item happened: "· 5 นาทีที่แล้ว" (PRD 7.3); hover shows the date and time. */
export function ActivityTime({ createdAt, now }: { createdAt: string; now: Date }) {
  const at = new Date(createdAt);
  return (
    <time
      dateTime={createdAt}
      title={`${formatThaiDate(at)} ${formatThaiTime(at)}`}
      className="text-xs text-muted"
    >
      · {formatRelativeThai(at, now)}
    </time>
  );
}
