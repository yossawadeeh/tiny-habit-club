import { useEffect, useRef } from "react";
import { useNavigate } from "react-router-dom";
import { Button } from "@/components/button";
import { useLogout } from "../api/use-session";

export interface LogoutDialogProps {
  onClose: () => void;
}

/** "ออกจากระบบไหม?" confirm (Look D account-menu.dc.html, state 2). */
export function LogoutDialog({ onClose }: LogoutDialogProps) {
  const logout = useLogout();
  const navigate = useNavigate();
  const cancelRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    cancelRef.current?.focus();
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
    };
  }, [onClose]);

  return (
    <div className="fixed inset-0 z-50 flex items-end justify-center bg-ink/50 p-4 md:items-center">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="logout-title"
        className="flex w-full max-w-sm flex-col gap-3 rounded-card bg-card p-6 shadow-pop"
      >
        <span aria-hidden="true" className="text-[40px] leading-none">
          👋
        </span>
        <h2 id="logout-title" className="m-0 text-xl font-extrabold">
          ออกจากระบบไหม?
        </h2>
        <p className="m-0 text-sm leading-relaxed text-ink-strong">
          ออกเฉพาะเครื่องนี้ เข้าใหม่เมื่อไหร่ ข้อมูลกับ Streak ยังอยู่ครบ
        </p>
        <div className="mt-1 flex justify-end gap-2">
          <Button ref={cancelRef} intent="secondary" size="sm" onClick={onClose}>
            ยกเลิก
          </Button>
          <Button
            intent="danger"
            size="sm"
            disabled={logout.isPending}
            onClick={() => {
              logout.mutate(undefined, {
                onSettled: () => {
                  void navigate("/login", { replace: true });
                },
              });
            }}
          >
            ออกจากระบบ
          </Button>
        </div>
      </div>
    </div>
  );
}
