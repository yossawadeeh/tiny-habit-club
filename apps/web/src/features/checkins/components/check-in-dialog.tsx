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
import { checkInMessageSchema, type CheckInMessageForm } from "../utils/check-in-schema";
import { MessageField } from "./message-field";

export interface CheckInDialogProps {
  clubId: string;
  onClose: () => void;
  onChanged: () => void;
}

/**
 * "Check-in วันนี้" sheet (Look D DailyCheckin). It asks the server for today
 * when it opens and sends that date back, so the day is the one the member
 * started on (E2, E19). The photo arrives with issue 013.
 */
export function CheckInDialog({ clubId, onClose, onChanged }: CheckInDialogProps) {
  const today = useTodayCheckIn(clubId);
  const create = useCreateCheckIn(clubId);
  const toast = useToast();
  const [day, setDay] = useState<string | null>(null);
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
        if (t.checkIn) {
          // Checked in from another tab or device meanwhile: just refresh.
          onChanged();
          onClose();
          return;
        }
        setDay(t.today);
      },
    });
  }, [loadToday, onChanged, onClose]);

  const onSubmit = handleSubmit(({ message }) => {
    if (!day || create.isPending) return;
    create.mutate(
      { date: day, message },
      {
        onSuccess: () => {
          toast.show("Check-in สำเร็จ");
          onChanged();
          onClose();
        },
      },
    );
  });

  return (
    <Dialog
      title="Check-in วันนี้"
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
          <Controller
            control={control}
            name="message"
            render={({ field }) => (
              <MessageField
                {...field}
                placeholder="วันนี้เป็นยังไงบ้าง"
                error={errors.message?.message}
              />
            )}
          />
          <p className="m-0 text-[13px] text-muted-strong">
            💡 Check-in แล้วยังแก้ข้อความได้ แต่ถ้าจะเปลี่ยนรูปต้องยกเลิกแล้ว Check-in ใหม่
          </p>
          {create.isError ? (
            <p role="alert" className="m-0 text-sm text-danger-ink">
              ⚠️ {toApiError(create.error).message}
            </p>
          ) : null}
          <Button type="submit" size="lg" block disabled={create.isPending}>
            ✓ Check-in
          </Button>
        </form>
      )}
    </Dialog>
  );
}
