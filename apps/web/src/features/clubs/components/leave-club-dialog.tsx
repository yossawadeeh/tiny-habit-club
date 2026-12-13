import { useNavigate } from "react-router-dom";
import { Button } from "@/components/button";
import { Dialog } from "@/components/dialog";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import { useLeaveClub } from "../api/use-clubs";

export interface LeaveClubDialogProps {
  clubId: string;
  onClose: () => void;
}

/** US-5.1 AC1: leaving needs a confirmation; afterwards the member lands on Home. */
export function LeaveClubDialog({ clubId, onClose }: LeaveClubDialogProps) {
  const leave = useLeaveClub(clubId);
  const navigate = useNavigate();
  const toast = useToast();
  return (
    <Dialog title="ออกจาก Club นี้?" onClose={onClose}>
      <p className="m-0 text-sm leading-relaxed text-ink-strong">
        คุณจะไม่เห็นข้อมูลของ Club อีก ส่วน Check-in ที่เคยทำยังอยู่ให้เพื่อนเห็น กลับเข้ามาได้ด้วย Invite Link
      </p>
      {leave.isError ? (
        <p role="alert" className="m-0 text-sm text-danger-ink">
          ⚠️ {toApiError(leave.error).message}
        </p>
      ) : null}
      <div className="flex justify-end gap-2">
        <Button intent="secondary" size="sm" data-autofocus onClick={onClose}>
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
