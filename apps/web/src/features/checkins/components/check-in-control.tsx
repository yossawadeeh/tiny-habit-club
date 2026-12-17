import { useCallback, useEffect, useRef, useState } from "react";
import { Button } from "@/components/button";
import { formatThaiTime } from "@/lib/thai-date";
import type { CheckIn } from "@/types/check-in";
import { CancelCheckInDialog } from "./cancel-check-in-dialog";
import { CheckInDialog } from "./check-in-dialog";
import { CheckInPhotoImage } from "@/components/check-in-photo-image";
import { PhotoViewer } from "@/components/photo-viewer";
import { EditMessageDialog } from "./edit-message-dialog";

export interface CheckInControlProps {
  clubId: string;
  /** My check-in today, from the club data (null = not yet). */
  checkIn: CheckIn | null;
  /** Called after any change so the page can refresh the club data. */
  onChanged: () => void;
  /** Home cards are narrower: the button fills the card. */
  block?: boolean;
  /**
   * Club page ([C #52]): once checked in, show only a small "✅ ทำแล้ว" chip that
   * calls this; the photo, message, edit and cancel live in the calendar popup.
   */
  onOpen?: () => void;
}

type Open = "check-in" | "edit" | "cancel" | "photo" | null;

/**
 * "✓ Check-in วันนี้" before, "✅ ทำแล้ว เมื่อ HH:MM น." with edit and cancel
 * after (PRD 6.2, Look D error-and-special-states.dc.html). The button opens the sheet; the sheet's
 * "✓ Check-in" saves (as the mockup, chosen over a one-tap check-in).
 */
export function CheckInControl({ clubId, checkIn, onChanged, block, onOpen }: CheckInControlProps) {
  const [open, setOpen] = useState<Open>(null);
  const close = useCallback(() => {
    setOpen(null);
  }, []);
  // Cancelling today (from the calendar popup) removes the chip that had
  // focus: hand it to the new "✓ Check-in วันนี้" button instead of the page.
  const checkInButton = useRef<HTMLButtonElement>(null);
  const had = useRef(checkIn !== null);
  useEffect(() => {
    if (had.current && checkIn === null) {
      const active = document.activeElement;
      if (!active || active === document.body) checkInButton.current?.focus();
    }
    had.current = checkIn !== null;
  }, [checkIn]);

  return (
    <>
      {checkIn && onOpen ? (
        <button
          type="button"
          aria-haspopup="dialog"
          onClick={onOpen}
          className="inline-flex min-h-12 items-center gap-1.5 self-start rounded-full bg-success-soft px-4 text-sm font-bold text-success-ink hover:bg-success-soft/70"
        >
          ✅ ทำแล้ว เมื่อ {formatThaiTime(new Date(checkIn.createdAt))}
          <span aria-hidden="true" className="text-base">
            ›
          </span>
        </button>
      ) : checkIn ? (
        <div className="flex items-start gap-3 rounded-input bg-success-soft p-3">
          {checkIn.hasPhoto ? (
            <button
              type="button"
              aria-label="ดูรูป Check-in"
              onClick={() => {
                setOpen("photo");
              }}
              className="size-16 shrink-0 overflow-hidden rounded-input bg-subtle"
            >
              <CheckInPhotoImage
                clubId={clubId}
                checkInId={checkIn.id}
                alt="รูป Check-in"
                fallback="🖼️"
                className="size-full object-cover"
              />
            </button>
          ) : null}
          <div className="flex min-w-0 flex-1 flex-col gap-1">
            <span className="font-bold text-success-ink">
              ✅ ทำแล้ว เมื่อ {formatThaiTime(new Date(checkIn.createdAt))}
            </span>
            {checkIn.message ? (
              <p className="m-0 break-words whitespace-pre-line text-sm text-ink-strong">
                “{checkIn.message}”
                {checkIn.editedAt ? <span className="text-muted"> · แก้ไขแล้ว</span> : null}
              </p>
            ) : null}
            {/* Secondary actions: small and quiet so the check-in itself leads. */}
            <div className="-ml-2 flex flex-wrap text-xs font-semibold text-muted-strong">
              <button
                type="button"
                onClick={() => {
                  setOpen("edit");
                }}
                className="min-h-touch rounded-full px-2 hover:bg-success/10 hover:text-ink"
              >
                ✏️ แก้ข้อความ
              </button>
              <button
                type="button"
                onClick={() => {
                  setOpen("cancel");
                }}
                className="min-h-touch rounded-full px-2 hover:bg-success/10 hover:text-ink"
              >
                ยกเลิก
              </button>
            </div>
          </div>
        </div>
      ) : (
        <Button
          ref={checkInButton}
          size="lg"
          block={block}
          onClick={() => {
            setOpen("check-in");
          }}
        >
          ✓ Check-in วันนี้
        </Button>
      )}
      {open === "check-in" ? (
        <CheckInDialog clubId={clubId} onClose={close} onChanged={onChanged} />
      ) : null}
      {open === "edit" && checkIn ? (
        <EditMessageDialog
          clubId={clubId}
          checkIn={checkIn}
          onClose={close}
          onChanged={onChanged}
        />
      ) : null}
      {open === "photo" && checkIn ? (
        <PhotoViewer clubId={clubId} checkIn={checkIn} onClose={close} />
      ) : null}
      {open === "cancel" && checkIn ? (
        <CancelCheckInDialog
          clubId={clubId}
          checkIn={checkIn}
          onClose={close}
          onChanged={onChanged}
        />
      ) : null}
    </>
  );
}
