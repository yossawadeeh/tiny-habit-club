import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { Button } from "@/components/button";
import { Dialog } from "@/components/dialog";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import { useEditCheckInMessage } from "../api/use-check-ins";
import { isStaleCheckIn } from "../utils/is-stale-check-in";
import { checkInMessageSchema, type CheckInMessageForm } from "../utils/check-in-schema";
import { MessageField } from "./message-field";

export interface EditMessageDialogProps {
  clubId: string;
  checkIn: CheckIn;
  onClose: () => void;
  onChanged: () => void;
}

/** Edit or clear the message; reactions stay (US-6.1 AC1.4). */
export function EditMessageDialog({ clubId, checkIn, onClose, onChanged }: EditMessageDialogProps) {
  const edit = useEditCheckInMessage(clubId, checkIn.id);
  const toast = useToast();
  const {
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<CheckInMessageForm>({
    resolver: zodResolver(checkInMessageSchema),
    defaultValues: { message: checkIn.message ?? "" },
  });

  const onSubmit = handleSubmit(({ message }) => {
    if (edit.isPending) return;
    edit.mutate(message, {
      onSuccess: () => {
        toast.show("บันทึกแล้ว");
        onChanged();
        onClose();
      },
      onError: (error) => {
        if (isStaleCheckIn(error)) onChanged();
      },
    });
  });

  return (
    <Dialog title="แก้ข้อความ" onClose={onClose}>
      <form noValidate onSubmit={(e) => void onSubmit(e)} className="flex flex-col gap-4">
        <Controller
          control={control}
          name="message"
          render={({ field }) => <MessageField {...field} error={errors.message?.message} />}
        />
        <p className="m-0 text-[13px] text-muted-strong">
          แก้ข้อความได้ตลอด (Reaction ยังอยู่) · ถ้าจะเปลี่ยนรูปต้องยกเลิก ซึ่งรูป ข้อความ และ Reaction จะหายไปด้วย
        </p>
        {edit.isError ? (
          <p role="alert" className="m-0 text-sm text-danger-ink">
            ⚠️ {toApiError(edit.error).message}
          </p>
        ) : null}
        <div className="flex justify-end gap-2">
          <Button intent="secondary" size="sm" onClick={onClose}>
            ไม่แก้
          </Button>
          <Button type="submit" size="sm" disabled={edit.isPending}>
            บันทึก
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
