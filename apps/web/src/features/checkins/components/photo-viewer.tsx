import { Dialog } from "@/components/dialog";
import { formatThaiDate, formatThaiTime } from "@/lib/thai-date";
import type { CheckIn } from "@/types/check-in";
import { checkInPhotoUrl } from "../api/checkins-api";

export interface PhotoViewerProps {
  clubId: string;
  checkIn: CheckIn;
  onClose: () => void;
}

/** Full photo (Look D DailyInteractions "ดูรูป Check-in"): ✕, Esc or the backdrop closes it. */
export function PhotoViewer({ clubId, checkIn, onClose }: PhotoViewerProps) {
  const at = new Date(checkIn.createdAt);
  return (
    <Dialog title="ดูรูป Check-in" onClose={onClose} closeOnBackdrop className="md:max-w-2xl">
      <img
        src={checkInPhotoUrl(clubId, checkIn.id)}
        alt="รูป Check-in เต็มจอ"
        className="max-h-[70dvh] w-full rounded-input bg-subtle object-contain"
      />
      <p className="m-0 text-sm text-muted-strong">
        {formatThaiDate(at)} {formatThaiTime(at)}
      </p>
      {checkIn.message ? (
        <p className="m-0 break-words text-ink-strong">“{checkIn.message}”</p>
      ) : null}
    </Dialog>
  );
}
