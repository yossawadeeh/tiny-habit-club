import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { Avatar } from "@/components/avatar";
import { NAV_LABEL } from "@/lib/nav-label";
import { cn } from "@/lib/utils";
import { useSession } from "../api/use-session";
import { LogoutDialog } from "./logout-dialog";

const itemClass =
  "flex min-h-12 w-full items-center gap-3 rounded-[14px] px-3.5 py-3 text-left text-[15px] font-semibold text-ink no-underline hover:bg-subtle hover:text-ink";

/** Account button at the bottom of the desktop sidebar; opens upward (PRD 6.1). */
export function AccountMenu() {
  const { data: user } = useSession();
  const [open, setOpen] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const wasConfirming = useRef(false);

  // The "ออกจากระบบ" item that had focus is gone by the time the confirmation closes, so the
  // shared Dialog has nothing to give focus back to: return it to the account button.
  useEffect(() => {
    if (wasConfirming.current && !confirming) buttonRef.current?.focus();
    wasConfirming.current = confirming;
  }, [confirming]);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", onDown);
    window.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      window.removeEventListener("keydown", onKey);
    };
  }, [open]);

  if (!user) return null;

  return (
    <div ref={rootRef} className="relative">
      {open ? (
        <div
          id="account-menu"
          role="menu"
          className="absolute bottom-full left-0 mb-2 flex w-[280px] animate-menu-in flex-col rounded-[20px] bg-card p-2 shadow-pop motion-reduce:animate-fade"
        >
          <AccountMenuItems
            onNavigate={() => {
              setOpen(false);
            }}
            onLogout={() => {
              setOpen(false);
              setConfirming(true);
            }}
          />
        </div>
      ) : null}
      <button
        ref={buttonRef}
        type="button"
        aria-label="เมนูบัญชี"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? "account-menu" : undefined}
        onClick={() => {
          setOpen((v) => !v);
        }}
        className="flex min-h-[52px] w-full items-center gap-2.5 rounded-2xl border-[1.5px] border-transparent bg-subtle px-2.5 py-2 text-left aria-expanded:border-ink-strong max-[1199px]:justify-center max-[1199px]:px-0"
      >
        <Avatar name={user.displayName} src={user.avatarUrl} />
        <span className={cn("flex min-w-0 flex-1 flex-col", NAV_LABEL)}>
          <b className="truncate text-sm">{user.displayName}</b>
          <span className="truncate text-xs text-muted">{user.email}</span>
        </span>
        <span aria-hidden="true" className="text-muted max-[1199px]:hidden">
          {open ? "▾" : "▴"}
        </span>
      </button>
      {confirming ? (
        <LogoutDialog
          onClose={() => {
            setConfirming(false);
          }}
        />
      ) : null}
    </div>
  );
}

export interface AccountMenuItemsProps {
  onNavigate?: () => void;
  onLogout: () => void;
}

/** The four account actions; used by the desktop menu and the mobile /account page. */
export function AccountMenuItems({ onNavigate, onLogout }: AccountMenuItemsProps) {
  return (
    <>
      <Link role="menuitem" to="/account/profile" className={itemClass} onClick={onNavigate}>
        👤 โปรไฟล์ของฉัน
      </Link>
      <Link role="menuitem" to="/account/password" className={itemClass} onClick={onNavigate}>
        🔑 เปลี่ยนรหัสผ่าน
      </Link>
      <Link role="menuitem" to="/account/join" className={itemClass} onClick={onNavigate}>
        🔗 เข้าร่วม Club
      </Link>
      <div className="mx-1.5 my-1 border-t border-line-soft" />
      <button
        type="button"
        role="menuitem"
        className={`${itemClass} cursor-pointer border-0 bg-transparent text-danger-ink hover:text-danger-ink`}
        onClick={onLogout}
      >
        🚪 ออกจากระบบ
      </button>
    </>
  );
}
