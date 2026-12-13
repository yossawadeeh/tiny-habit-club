import { useId, useState } from "react";
import { Button } from "@/components/button";
import { Dialog } from "@/components/dialog";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import type { Member } from "../api/clubs-api";
import { useRemoveMember } from "../api/use-clubs";

export interface RemoveMemberDialogProps {
  clubId: string;
  member: Pick<Member, "userId" | "displayName">;
  onClose: () => void;
  /** After a successful removal, once the dialog has closed. */
  onRemoved?: () => void;
}

/**
 * US-5.2 AC1, AC4: removing needs a confirmation, and resetting the invite link
 * comes ticked by default ([C #38]). It can't be closed while the request runs.
 */
export function RemoveMemberDialog({
  clubId,
  member,
  onClose,
  onRemoved,
}: RemoveMemberDialogProps) {
  const remove = useRemoveMember(clubId);
  const toast = useToast();
  const [resetInvite, setResetInvite] = useState(true);
  const checkboxId = useId();
  const name = member.displayName;
  const close = () => {
    if (!remove.isPending) onClose();
  };
  return (
    <Dialog title={`ลบ ${name} ออกจาก Club?`} onClose={close} busy={remove.isPending}>
      <p className="m-0 text-sm leading-relaxed text-ink-strong">
        {name}จะถูกตัดออกจาก Club ทันที ส่วน Check-in และข้อความเดิมยังอยู่ให้สมาชิกที่เหลือเห็น
      </p>
      <div className="flex flex-col gap-1">
        <label
          htmlFor={checkboxId}
          className="flex min-h-touch items-center gap-2.5 text-sm font-semibold"
        >
          <input
            id={checkboxId}
            type="checkbox"
            checked={resetInvite}
            disabled={remove.isPending}
            onChange={(e) => {
              setResetInvite(e.target.checked);
            }}
            className="size-5 accent-brand"
          />
          🔄 รีเซ็ต Invite Link ด้วย
        </label>
        <span className="text-[13px] leading-normal text-muted">
          ถ้าไม่รีเซ็ต {name}ยังใช้ลิงก์เดิมกลับเข้ามาได้ · ถ้ารีเซ็ต ลิงก์เดิมที่ส่งให้คนอื่นไว้จะใช้ไม่ได้ด้วย
        </span>
      </div>
      {remove.isError ? (
        <p role="alert" className="m-0 text-sm text-danger-ink">
          ⚠️ {toApiError(remove.error).message}
        </p>
      ) : null}
      <div className="flex justify-end gap-2">
        <Button
          intent="secondary"
          size="sm"
          data-autofocus
          disabled={remove.isPending}
          onClick={close}
        >
          ยกเลิก
        </Button>
        <Button
          intent="danger"
          size="sm"
          disabled={remove.isPending}
          onClick={() => {
            remove.mutate(
              { userId: member.userId, resetInvite },
              {
                onSuccess: () => {
                  toast.show(`ลบ ${name} ออกจาก Club แล้ว`);
                  onClose();
                  // After the dialog's own cleanup hands focus back (to the removed row's button).
                  window.setTimeout(() => onRemoved?.(), 0);
                },
              },
            );
          }}
        >
          {remove.isPending ? "กำลังลบ…" : "ลบออก"}
        </Button>
      </div>
    </Dialog>
  );
}
