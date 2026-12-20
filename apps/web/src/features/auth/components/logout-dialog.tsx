import { useNavigate } from "react-router-dom";
import { Button } from "@/components/button";
import { Dialog } from "@/components/dialog";
import { useLogout } from "../api/use-session";

export interface LogoutDialogProps {
  onClose: () => void;
}

/**
 * "ออกจากระบบไหม?" confirm (Look D account-menu.dc.html, state 2). Built on the shared
 * Dialog, which draws it in <body>: the desktop menu that opens it is a sticky sidebar
 * (task 067), and a fixed overlay inside that would only count above the sidebar's own
 * content and be painted over by the page (task 068).
 */
export function LogoutDialog({ onClose }: LogoutDialogProps) {
  const logout = useLogout();
  const navigate = useNavigate();

  return (
    <Dialog
      title="ออกจากระบบไหม?"
      icon="👋"
      hideClose
      busy={logout.isPending}
      onClose={onClose}
      className="md:max-w-sm"
    >
      <p className="m-0 text-sm leading-relaxed text-ink-strong">
        ออกเฉพาะเครื่องนี้ เข้าใหม่เมื่อไหร่ ข้อมูลกับ Streak ยังอยู่ครบ
      </p>
      <div className="flex justify-end gap-2">
        <Button intent="secondary" size="sm" onClick={onClose}>
          ยกเลิก
        </Button>
        <Button
          intent="danger"
          size="sm"
          disabled={logout.isPending}
          onClick={() => {
            logout.mutate(undefined, {
              onSettled: () => {
                void navigate("/", { replace: true });
              },
            });
          }}
        >
          ออกจากระบบ
        </Button>
      </div>
    </Dialog>
  );
}
