import { useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { Button } from "@/components/button";
import { Dialog } from "@/components/dialog";
import { useClubGone } from "../api/use-clubs";

/** revoked = I left in another tab or was removed; deleted = the owner deleted the club. */
export type ClubGoneReason = "revoked" | "deleted";

const COPY: Record<ClubGoneReason, { icon: string; title: string }> = {
  // [C #36], E5: the same words whether I left elsewhere or was removed.
  revoked: { icon: "🚪", title: "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว" },
  deleted: { icon: "🗑️", title: "Club นี้ถูกลบแล้ว" },
};

export interface ClubGoneDialogProps {
  clubId: string;
  reason: ClubGoneReason;
}

/**
 * Shown on the club page when access ends while it is open (US-5.1 AC3,
 * US-5.2 AC2, US-5.3 AC3, E6; Look D membership-states / error-and-special-states).
 * The club leaves the left menu and Home at once; ตกลง (or ✕, Esc) goes Home.
 */
export function ClubGoneDialog({ clubId, reason }: ClubGoneDialogProps) {
  const navigate = useNavigate();
  const gone = useClubGone(clubId);
  useEffect(() => {
    gone.unlist();
  }, [gone]);
  const goHome = () => {
    gone.forget();
    void navigate("/home", { replace: true });
  };
  const { icon, title } = COPY[reason];
  return (
    <Dialog title={title} description="ระบบจะพาคุณกลับหน้าแรก" onClose={goHome}>
      <p aria-hidden="true" className="m-0 text-center text-5xl">
        {icon}
      </p>
      <div className="flex justify-end">
        <Button intent="dark" size="sm" data-autofocus onClick={goHome}>
          ตกลง
        </Button>
      </div>
    </Dialog>
  );
}
