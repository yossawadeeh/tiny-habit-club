import { useCallback, useState } from "react";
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
}

type Open = "check-in" | "edit" | "cancel" | "photo" | null;

/**
 * "✓ Check-in วันนี้" before, "✅ ทำแล้ว เมื่อ HH:MM น." with edit and cancel
 * after (PRD 6.2, Look D error-and-special-states.dc.html). The button opens the sheet; the sheet's
 * "✓ Check-in" saves (as the mockup, chosen over a one-tap check-in).
 */
export function CheckInControl({ clubId, checkIn, onChanged, block }: CheckInControlProps) {
  const [open, setOpen] = useState<Open>(null);
  const close = useCallback(() => {
    setOpen(null);
  }, []);

  return (
    <>
      {checkIn ? (
        <div className="flex flex-col gap-2 rounded-input bg-success-soft px-4 py-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="font-bold text-success-ink">
              ✅ ทำแล้ว เมื่อ {formatThaiTime(new Date(checkIn.createdAt))}
            </span>
            <div className="flex gap-1">
              <Button
                intent="ghost"
                size="sm"
                onClick={() => {
                  setOpen("edit");
                }}
              >
                ✏️ แก้ข้อความ
              </Button>
              <Button
                intent="ghost"
                size="sm"
                onClick={() => {
                  setOpen("cancel");
                }}
              >
                ยกเลิก
              </Button>
            </div>
          </div>
          {checkIn.hasPhoto || checkIn.message ? (
            <div className="flex items-start gap-3">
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
              {checkIn.message ? (
                <p className="m-0 min-w-0 break-words text-sm text-ink-strong">
                  “{checkIn.message}”
                  {checkIn.editedAt ? <span className="text-muted"> · แก้ไขแล้ว</span> : null}
                </p>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : (
        <Button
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
