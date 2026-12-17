import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useState } from "react";
import { Button } from "@/components/button";
import { formatThaiDate, parseAppDate } from "@/lib/thai-date";
import { checkInKeys, useCheckInDay } from "../api/use-check-ins";
import { CheckInDialog } from "./check-in-dialog";

export interface BackdateBarProps {
  clubId: string;
  /** Called after a backdate or a cancel so the page can refresh its data. */
  onChanged: () => void;
}

/**
 * The bar above the club page (PRD 6.2): yesterday not checked in yet → offer
 * "Check-in ย้อนหลัง" until midnight (BR-C3). Nothing otherwise: a check-in on
 * yesterday, backdated or not, is seen and cancelled from my calendar ([C #42], [C #52]).
 */
export function BackdateBar({ clubId, onChanged }: BackdateBarProps) {
  const { data } = useCheckInDay(clubId);
  const qc = useQueryClient();
  const [backdating, setBackdating] = useState<string | null>(null);
  const close = useCallback(() => {
    setBackdating(null);
  }, []);
  const changed = useCallback(() => {
    void qc.invalidateQueries({ queryKey: checkInKeys.day(clubId) });
    onChanged();
  }, [qc, clubId, onChanged]);

  const dialogs = (
    <>
      {backdating ? (
        <CheckInDialog clubId={clubId} backdate={backdating} onClose={close} onChanged={changed} />
      ) : null}
    </>
  );
  if (!data) return dialogs;
  const { date, canBackdate, checkIn } = data.yesterday;
  const when = `เมื่อวาน (${formatThaiDate(parseAppDate(date))})`;

  // Backdated already: nothing to nag about. It shows (and is cancelled) in
  // my calendar's popup for yesterday ([C #52]).
  if (checkIn || !canBackdate) return dialogs;
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 rounded-input bg-warn-soft px-4 py-3">
      <span className="text-sm font-bold text-warn-ink">
        {when} ยังไม่ได้ Check-in · ย้อนหลังได้ถึงเที่ยงคืนนี้
      </span>
      <Button
        intent="secondary"
        size="sm"
        onClick={() => {
          setBackdating(date);
        }}
      >
        Check-in ย้อนหลัง
      </Button>
      {dialogs}
    </div>
  );
}
