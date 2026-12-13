import { useEffect, useRef, useState } from "react";
import { LeaveClubDialog } from "./leave-club-dialog";

const itemClass =
  "flex min-h-touch w-full cursor-pointer items-center rounded-[12px] border-0 bg-transparent px-3 text-left text-sm font-semibold hover:bg-subtle";

export interface ClubMemberMenuProps {
  clubId: string;
}

/** The "⋯" menu a non-owner member sees in the club header (PRD 6.2, Look D DailyClubMember). */
export function ClubMemberMenu({ clubId }: ClubMemberMenuProps) {
  const [open, setOpen] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);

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

  return (
    <div ref={rootRef} className="relative inline-flex">
      <button
        ref={triggerRef}
        type="button"
        aria-label="เมนูเพิ่มเติม"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? "club-member-menu" : undefined}
        onClick={() => {
          setOpen((v) => !v);
        }}
        className="flex size-touch items-center justify-center rounded-full border-[1.5px] border-line bg-card text-lg font-extrabold text-ink hover:bg-subtle aria-expanded:border-ink-strong"
      >
        ⋯
      </button>
      {open ? (
        <div
          id="club-member-menu"
          role="menu"
          className="absolute top-full right-0 z-10 mt-2 flex w-[220px] flex-col rounded-2xl bg-card p-1.5 shadow-pop"
        >
          <button
            type="button"
            role="menuitem"
            className={`${itemClass} text-danger-ink`}
            onClick={() => {
              // The dialog hands focus back to what had it; this item is about to unmount.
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
          clubId={clubId}
          onClose={() => {
            setLeaving(false);
          }}
        />
      ) : null}
    </div>
  );
}
