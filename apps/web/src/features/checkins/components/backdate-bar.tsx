import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useState } from "react";
import { Button } from "@/components/button";
import { formatThaiDate, parseAppDate } from "@/lib/thai-date";
import type { CheckIn } from "@/types/check-in";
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
  const [backdating, setBackdating] = useState<string | null>(null);
  // Kept here, not read from the latest data, so a dialog stays as opened even
  // if a refetch changes or removes the bar meanwhile.
  const [cancelling, setCancelling] = useState<CheckIn | null>(null);
  const close = useCallback(() => {
    setBackdating(null);
    setCancelling(null);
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
      {cancelling ? (
        <CancelCheckInDialog
          clubId={clubId}
          checkIn={cancelling}
          yesterday
          onClose={close}
          onChanged={changed}
        />
      ) : null}
    </>
  );
  if (!data) return dialogs;
  const { date, canBackdate, checkIn } = data.yesterday;
  const when = `เมื่อวาน (${formatThaiDate(parseAppDate(date))})`;

  if (checkIn?.isBackdated) {
    return (
      // A done backdate is a quiet note, not a card: nothing is left to do but maybe undo it.
      <div className="flex flex-wrap items-center gap-x-1 px-1 text-sm text-muted-strong">
        <span>↩️ {when} Check-in ย้อนหลังแล้ว</span>
        <span aria-hidden="true">·</span>
        <button
          type="button"
          onClick={() => {
            setCancelling(checkIn);
          }}
          className="min-h-touch rounded-full px-2 font-semibold text-muted-strong underline underline-offset-2 hover:text-ink"
        >
          ยกเลิก
        </button>
        {dialogs}
      </div>
    );
  }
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
