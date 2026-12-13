import { useNavigate } from "react-router-dom";
import { Button } from "@/components/button";
import { Dialog } from "@/components/dialog";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import type { Club } from "../api/clubs-api";
import { useLeaveClub } from "../api/use-clubs";

export interface LeaveClubDialogProps {
  club: Pick<Club, "id" | "emoji" | "name">;
  onClose: () => void;
}

/**
 * US-5.1 AC1: leaving needs a confirmation; afterwards the member lands on
 * Home. While the request runs the dialog can't be closed, so the toast and the
 * move to Home always happen.
 */
export function LeaveClubDialog({ club, onClose }: LeaveClubDialogProps) {
  const leave = useLeaveClub(club.id);
  const navigate = useNavigate();
  const toast = useToast();
  const close = () => {
    if (!leave.isPending) onClose();
  };
  return (
    <Dialog title={`ออกจาก ${club.emoji} ${club.name}?`} onClose={close} busy={leave.isPending}>
      <p className="m-0 text-sm leading-relaxed text-ink-strong">
        คุณจะดูข้อมูลของ Club นี้ไม่ได้อีก ส่วน Check-in ที่เคยทำจะยังอยู่ให้เพื่อนเห็น ถ้ากลับมาใหม่ด้วย Invite Link
        Streak จะเริ่มนับใหม่
      </p>
      {leave.isError ? (
        <p role="alert" className="m-0 text-sm text-danger-ink">
          ⚠️ {toApiError(leave.error).message}
        </p>
      ) : null}
      <div className="flex justify-end gap-2">
        <Button
          intent="secondary"
          size="sm"
          data-autofocus
          disabled={leave.isPending}
          onClick={close}
        >
          ยกเลิก
        </Button>
        <Button
          intent="danger"
          size="sm"
          disabled={leave.isPending}
          onClick={() => {
            leave.mutate(undefined, {
              onSuccess: () => {
                toast.show("ออกจาก Club แล้ว");
                void navigate("/home", { replace: true });
              },
            });
          }}
        >
          {leave.isPending ? "กำลังออก…" : "ออกจาก Club"}
        </Button>
      </div>
    </Dialog>
  );
}
