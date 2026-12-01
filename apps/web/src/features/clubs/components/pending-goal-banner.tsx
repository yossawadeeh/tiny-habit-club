import { formatThaiDate, parseAppDate } from "@/lib/thai-date";
import type { Goal } from "../utils/goal";
import { goalLabelWithIcon } from "../utils/goal";

export interface PendingGoalBannerProps {
  pending: Goal;
}

/** "ตั้งแต่ อา. 29 พ.ย. 2569 เป้าของ Club จะเปลี่ยนเป็น ☀️ ทุกวัน" — shown to every member (PRD 6.2). */
export function PendingGoalBanner({ pending }: PendingGoalBannerProps) {
  return (
    <div
      role="status"
      className="flex gap-2.5 rounded-input bg-warn-soft px-4 py-3 text-sm leading-normal text-warn-ink"
    >
      <span aria-hidden="true">🗓️</span>
      <span>
        ตั้งแต่ <b>{formatThaiDate(parseAppDate(pending.effectiveFrom))}</b> เป้าของ Club จะเปลี่ยนเป็น{" "}
        <b>{goalLabelWithIcon(pending)}</b>
      </span>
    </div>
  );
}
