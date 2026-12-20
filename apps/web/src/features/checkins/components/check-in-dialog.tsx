import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { Button } from "@/components/button";
import { Dialog } from "@/components/dialog";
import { Skeleton } from "@/components/skeleton";
import { useToast } from "@/components/toast";
import { formatThaiDate, parseAppDate } from "@/lib/thai-date";
import { toApiError } from "@/service/api-error";
import { useCreateCheckIn, useTodayCheckIn } from "../api/use-check-ins";
import { usePhotoAttachment } from "../hooks/use-photo-attachment";
import { checkInMessageSchema, type CheckInMessageForm } from "../utils/check-in-schema";
import { MessageField } from "./message-field";
import { PhotoPicker } from "./photo-picker";

export interface CheckInDialogProps {
  clubId: string;
  onClose: () => void;
  onChanged: () => void;
  /** Called once the check-in is saved (not when it turned out to be there already): M1 plays after this. */
  onCreated?: () => void;
  /**
   * Check in for this day instead of today (US-6.2, BR-C3): yesterday as the
   * calendar offered it ([C #63]). If the server's yesterday is another day by the
   * time the sheet opens, the window has passed and the sheet closes.
   */
  backdate?: string;
}

/**
 * "Check-in วันนี้" sheet (Look D check-in.dc.html), or "Check-in ย้อนหลัง" for
 * yesterday. It asks the server for the day when it opens and sends that date
 * back, so the day is the one the member started on (E2, E19). A photo is uploaded as soon as it is picked and sent
 * as fileId; nothing is saved until "✓ Check-in" (AC1.5, ADR 0004).
 */
export function CheckInDialog({
  clubId,
  onClose,
  onChanged,
  onCreated,
  backdate,
}: CheckInDialogProps) {
  const today = useTodayCheckIn(clubId);
  const create = useCreateCheckIn(clubId);
  const toast = useToast();
  const [day, setDay] = useState<string | null>(null);
  const { photo, pick, retry, remove } = usePhotoAttachment();
  const {
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<CheckInMessageForm>({
    resolver: zodResolver(checkInMessageSchema),
    defaultValues: { message: "" },
  });

  const { mutate: loadToday } = today;
  useEffect(() => {
    loadToday(undefined, {
      onSuccess: (t) => {
        const target = backdate
          ? {
              ...t.yesterday,
              canBackdate: t.yesterday.canBackdate && t.yesterday.date === backdate,
            }
          : { date: t.today, canBackdate: true, checkIn: t.checkIn };
        if (target.checkIn || !target.canBackdate) {
          // Checked in from another tab or device meanwhile, or the backdate
          // window has passed: just refresh.
          onChanged();
          onClose();
          return;
        }
        setDay(target.date);
      },
    });
  }, [loadToday, onChanged, onClose, backdate]);

  const onSubmit = handleSubmit(({ message }) => {
    if (!day || create.isPending) return;
    if (photo.status === "uploading" || photo.status === "failed") return;
    create.mutate(
      photo.status === "ready"
        ? { date: day, message, fileId: photo.fileId }
        : { date: day, message },
      {
        onSuccess: (c) => {
          // Saved after midnight lands on yesterday as backdated ([C #43]): say so.
          toast.show(c.isBackdated ? "Check-in ย้อนหลังสำเร็จ" : "Check-in สำเร็จ");
          // Saved after midnight lands on yesterday: today's button does not change, nothing to celebrate.
          if (!c.isBackdated) onCreated?.();
          onChanged();
          onClose();
        },
        onError: (err) => {
          const { code, message: text } = toApiError(err);
          // The photo was used up or removed meanwhile: pick it again.
          if (code === "CHECKIN_FILE_INVALID") remove();
          // The day moved on while the sheet was open: its date is out of reach.
          if (code === "CHECKIN_DATE_INVALID" || code === "CHECKIN_BACKDATE_TOO_EARLY") {
            toast.show(text);
            onChanged();
            onClose();
          }
        },
      },
    );
  });

  return (
    <Dialog
      title={backdate ? "Check-in ย้อนหลัง" : "Check-in วันนี้"}
      onClose={onClose}
      description={day ? formatThaiDate(parseAppDate(day)) : null}
    >
      {today.isError ? (
        <div role="alert" className="flex flex-col items-start gap-3">
          <p className="m-0">{toApiError(today.error).message}</p>
          <Button
            intent="secondary"
            size="sm"
            onClick={() => {
              loadToday();
            }}
          >
            ลองใหม่
          </Button>
        </div>
      ) : !day ? (
        <div aria-busy="true" aria-label="กำลังโหลด" className="flex flex-col gap-3">
          <Skeleton className="h-24 w-full" />
          <Skeleton className="h-12 w-full" />
        </div>
      ) : (
        <form noValidate onSubmit={(e) => void onSubmit(e)} className="flex flex-col gap-4">
          <PhotoPicker photo={photo} onPick={pick} onRetry={retry} onRemove={remove} />
          <Controller
            control={control}
            name="message"
            render={({ field }) => (
              <MessageField
                {...field}
                placeholder={backdate ? "เมื่อวานเป็นยังไงบ้าง" : "วันนี้เป็นยังไงบ้าง"}
                error={errors.message?.message}
              />
            )}
          />
          <p className="m-0 text-note text-muted-strong">
            💡 Check-in แล้วยังแก้ข้อความได้ แต่ถ้าจะเปลี่ยนรูปต้องยกเลิกแล้ว Check-in ใหม่
          </p>
          {create.isError ? (
            <p role="alert" className="m-0 text-sm text-danger-ink">
              ⚠️ {toApiError(create.error).message}
            </p>
          ) : null}
          <Button
            type="submit"
            size="lg"
            block
            disabled={create.isPending || photo.status === "uploading" || photo.status === "failed"}
          >
            {photo.status === "uploading" ? "กำลังอัปโหลดรูป…" : "✓ Check-in"}
          </Button>
        </form>
      )}
    </Dialog>
  );
}
