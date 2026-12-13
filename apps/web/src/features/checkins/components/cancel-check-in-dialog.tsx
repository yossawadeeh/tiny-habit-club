import { Button } from "@/components/button";
import { Dialog } from "@/components/dialog";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import { useCancelCheckIn } from "../api/use-check-ins";
import { isStaleCheckIn } from "../utils/is-stale-check-in";

export interface CancelCheckInDialogProps {
  clubId: string;
  checkIn: CheckIn;
  onClose: () => void;
  onChanged: () => void;
  /** The check-in is yesterday's (BR-C4: cancellable until the end of today). */
  yesterday?: boolean;
}

/** Cancelling deletes the photo, message and reactions for good (US-6.3 AC2), so ask first. */
export function CancelCheckInDialog({
  clubId,
  checkIn,
  onClose,
  onChanged,
  yesterday,
}: CancelCheckInDialogProps) {
  const cancel = useCancelCheckIn(clubId, checkIn.id);
  const toast = useToast();
  return (
    <Dialog
      title={yesterday ? "ยกเลิก Check-in ของเมื่อวานไหม?" : "ยกเลิก Check-in วันนี้ไหม?"}
      onClose={onClose}
    >
      <p className="m-0 text-sm leading-relaxed text-ink-strong">
        {yesterday
          ? "รูป ข้อความ และ Reaction ของ Check-in นี้จะถูกลบถาวร ถ้ายังไม่เที่ยงคืนจะ Check-in ย้อนหลังใหม่ได้"
          : "รูป ข้อความ และ Reaction ของ Check-in นี้จะถูกลบถาวร แล้วจะ Check-in ใหม่ได้ตามปกติ"}
      </p>
      {cancel.isError ? (
        <p role="alert" className="m-0 text-sm text-danger-ink">
          ⚠️ {toApiError(cancel.error).message}
        </p>
      ) : null}
      <div className="flex justify-end gap-2">
        <Button intent="secondary" size="sm" data-autofocus onClick={onClose}>
          ไม่ยกเลิก
        </Button>
        <Button
          intent="danger"
          size="sm"
          disabled={cancel.isPending}
          onClick={() => {
            cancel.mutate(undefined, {
              onSuccess: () => {
                toast.show("ยกเลิก Check-in แล้ว");
                onChanged();
                onClose();
              },
              onError: (error) => {
                if (isStaleCheckIn(error)) onChanged();
              },
            });
          }}
        >
          ยกเลิก Check-in
        </Button>
      </div>
    </Dialog>
  );
}
