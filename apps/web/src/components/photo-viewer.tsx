import type { ReactNode } from "react";
import { Dialog } from "@/components/dialog";
import { formatThaiDate, formatThaiTime } from "@/lib/thai-date";
import type { CheckIn } from "@/types/check-in";
import { CheckInPhotoImage } from "./check-in-photo-image";

export interface PhotoViewerProps {
  clubId: string;
  checkIn: CheckIn;
  onClose: () => void;
  /** Whose check-in it is, shown above the time. */
  author?: string;
  /** Under the message, e.g. the check-in's reactions (a feature passes them in; this is shared UI). */
  footer?: ReactNode;
}

/**
 * Full photo (Look D interactions.dc.html "ดูรูป Check-in"): ✕, Esc or the
 * backdrop closes it. Shows who, when and the message, then the footer.
 */
export function PhotoViewer({ clubId, checkIn, onClose, author, footer }: PhotoViewerProps) {
  const at = new Date(checkIn.createdAt);
  return (
    <Dialog title="ดูรูป Check-in" onClose={onClose} closeOnBackdrop className="md:max-w-2xl">
      <CheckInPhotoImage
        clubId={clubId}
        checkInId={checkIn.id}
        alt="รูป Check-in เต็มจอ"
        fallback="โหลดรูปไม่ได้ ลองปิดแล้วเปิดใหม่อีกครั้ง"
        className="max-h-[70dvh] min-h-40 w-full rounded-input bg-subtle object-contain"
      />
      <p className="m-0 text-sm text-muted-strong">
        {author ? <b className="break-words text-ink-strong">{author} · </b> : null}
        {formatThaiDate(at)} {formatThaiTime(at)}
      </p>
      {checkIn.message ? (
        <p className="m-0 break-words text-ink-strong">“{checkIn.message}”</p>
      ) : null}
      {footer}
    </Dialog>
  );
}
