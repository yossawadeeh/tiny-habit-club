import { useEffect, useId, useRef, useState } from "react";
import type { Club } from "../api/clubs-api";
import { LeaveClubDialog } from "./leave-club-dialog";

export interface ClubMemberMenuProps {
  club: Club;
}

/**
 * The "⋯" a non-owner member sees in the club header (PRD 6.2, Look D
 * club-member.dc.html). One action, so it is a disclosure: a button that shows a
 * panel with a plain button, not an ARIA menu.
 */
export function ClubMemberMenu({ club }: ClubMemberMenuProps) {
  const [open, setOpen] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const panelId = useId();

  useEffect(() => {
    if (!open) return;
    const root = rootRef.current;
    const onDown = (e: MouseEvent) => {
      if (!root?.contains(e.target as Node)) setOpen(false);
    };
    // Focus leaving the trigger + panel (Tab past it, or out of the page) closes it.
    const onFocusOut = (e: FocusEvent) => {
      if (!root?.contains(e.relatedTarget as Node | null)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen(false);
        triggerRef.current?.focus();
      }
    };
    document.addEventListener("mousedown", onDown);
    root?.addEventListener("focusout", onFocusOut);
    window.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      root?.removeEventListener("focusout", onFocusOut);
      window.removeEventListener("keydown", onKey);
    };
  }, [open]);

  return (
    <div ref={rootRef} className="relative inline-flex">
      <button
        ref={triggerRef}
        type="button"
        aria-label="เมนูเพิ่มเติม"
        aria-expanded={open}
        aria-controls={open ? panelId : undefined}
        onClick={() => {
          setOpen((v) => !v);
        }}
        className="flex size-touch items-center justify-center rounded-full border-[1.5px] border-line bg-card text-lg font-extrabold text-ink hover:bg-subtle aria-expanded:border-ink-strong"
      >
        ⋯
      </button>
      {open ? (
        <div
          id={panelId}
          className="absolute top-full right-0 z-10 mt-2 flex w-[220px] animate-menu-in flex-col rounded-2xl bg-card p-1.5 shadow-pop motion-reduce:animate-fade"
        >
          <button
            type="button"
            className="flex min-h-touch w-full cursor-pointer items-center rounded-[12px] border-0 bg-transparent px-3 text-left text-sm font-semibold text-danger-ink hover:bg-subtle"
            onClick={() => {
              // The dialog hands focus back to what had it; this button is about to unmount.
              triggerRef.current?.focus();
              setOpen(false);
              setLeaving(true);
            }}
          >
            🚪 ออกจาก Club
          </button>
        </div>
      ) : null}
      {leaving ? (
        <LeaveClubDialog
          club={club}
          onClose={() => {
            setLeaving(false);
          }}
        />
      ) : null}
    </div>
  );
}
