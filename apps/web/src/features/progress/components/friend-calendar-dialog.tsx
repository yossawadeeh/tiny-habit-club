import { Dialog } from "@/components/dialog";
import { periodUnit } from "@/lib/progress";
import type { PeriodProgress } from "@/types/progress";
import type { MemberSummary } from "../api/progress-api";
import { MemberCalendar } from "./member-calendar";

export interface FriendCalendarDialogProps {
  clubId: string;
  member: MemberSummary;
  progress: PeriodProgress;
  onClose: () => void;
}

/**
 * A friend's calendar in a modal, opened from their row ([C #34], US-7.2
 * AC4). Read only: no cancel button on someone else's days.
 */
export function FriendCalendarDialog({
  clubId,
  member,
  progress,
  onClose,
}: FriendCalendarDialogProps) {
  const unit = periodUnit(progress.streak.goalType);
  return (
    <Dialog
      title={`📅 ปฏิทินของ${member.displayName}`}
      description={`🔥 ${String(progress.streak.current)} ${unit} · ยาวสุด ${String(progress.streak.longest)} ${unit}`}
      onClose={onClose}
      closeOnBackdrop
    >
      <MemberCalendar clubId={clubId} memberId={member.id} />
    </Dialog>
  );
}
