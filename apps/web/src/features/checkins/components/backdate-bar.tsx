import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useState } from "react";
import { Button } from "@/components/button";
import { formatThaiDate, parseAppDate } from "@/lib/thai-date";
import { checkInKeys, useCheckInDay } from "../api/use-check-ins";
import { CancelCheckInDialog } from "./cancel-check-in-dialog";
import { CheckInDialog } from "./check-in-dialog";

export interface BackdateBarProps {
  clubId: string;
  /** Called after a backdate or a cancel so the page can refresh its data. */
  onChanged: () => void;
}

/**
 * The bar above the club page (PRD 6.2): yesterday not checked in yet → offer
 * "Check-in ย้อนหลัง" until midnight (BR-C3); backdated → say so with "ยกเลิก"
 * ([C #32]). Nothing when yesterday is out of reach or was checked in on the
 * day — that one is cancelled from the history calendar ([C #42]).
 */
export function BackdateBar({ clubId, onChanged }: BackdateBarProps) {
  const { data } = useCheckInDay(clubId);
  const qc = useQueryClient();
  const [open, setOpen] = useState<"check-in" | "cancel" | null>(null);
  const close = useCallback(() => {
    setOpen(null);
  }, []);
  const changed = useCallback(() => {
    void qc.invalidateQueries({ queryKey: checkInKeys.day(clubId) });
    onChanged();
  }, [qc, clubId, onChanged]);

  if (!data) return null;
  const { date, canBackdate, checkIn } = data.yesterday;
  const when = `เมื่อวาน (${formatThaiDate(parseAppDate(date))})`;

  if (checkIn?.isBackdated) {
    return (
      <div className="flex flex-wrap items-center justify-between gap-2 rounded-input bg-subtle px-4 py-3">
        <span className="text-sm font-bold text-ink-strong">↩️ {when} Check-in ย้อนหลังแล้ว</span>
        <Button
          intent="ghost"
          size="sm"
          onClick={() => {
            setOpen("cancel");
          }}
        >
          ยกเลิก
        </Button>
        {open === "cancel" ? (
          <CancelCheckInDialog
            clubId={clubId}
            checkIn={checkIn}
            yesterday
            onClose={close}
            onChanged={changed}
          />
        ) : null}
      </div>
    );
  }
  if (checkIn || !canBackdate) return null;
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 rounded-input bg-warn-soft px-4 py-3">
      <span className="text-sm font-bold text-warn-ink">
        {when} ยังไม่ได้ Check-in · ย้อนหลังได้ถึงเที่ยงคืนนี้
      </span>
      <Button
        intent="secondary"
        size="sm"
        onClick={() => {
          setOpen("check-in");
        }}
      >
        Check-in ย้อนหลัง
      </Button>
      {open === "check-in" ? (
        <CheckInDialog clubId={clubId} backdate={date} onClose={close} onChanged={changed} />
      ) : null}
    </div>
  );
}
