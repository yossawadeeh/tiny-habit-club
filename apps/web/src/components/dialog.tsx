import { useEffect, useId, useRef, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";

export interface DialogProps {
  title: string;
  onClose: () => void;
  children: ReactNode;
  /** Small text under the title. */
  description?: ReactNode;
  /** Close when the dim backdrop is clicked. Off for forms, so typing isn't lost by a stray tap. */
  closeOnBackdrop?: boolean;
  /** An action is in flight: ✕ is disabled and Escape/backdrop are ignored, so it can finish. */
  busy?: boolean;
  /** Big emoji above the title (confirmation popups). */
  icon?: string;
  /** No ✕ in the corner: the buttons inside are the only ways out besides Escape. */
  hideClose?: boolean;
  className?: string;
}

/** Open dialogs, oldest first: only the top one answers Escape, so a popup over another closes alone. */
const openDialogs: symbol[] = [];

const FOCUSABLE =
  'a[href], button:not(:disabled), input:not(:disabled):not([type="hidden"]), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])';

/**
 * Modal shell: a bottom sheet on mobile, centred on wider screens. Escape and
 * the ✕ button close it; focus moves into it and back to where it was.
 */
export function Dialog({
  title,
  onClose,
  children,
  description,
  closeOnBackdrop = false,
  busy = false,
  icon,
  hideClose = false,
  className,
}: DialogProps) {
  const titleId = useId();
  const reduced = useReducedMotion();
  const panelRef = useRef<HTMLDivElement>(null);
  const backdropRef = useRef<HTMLDivElement>(null);
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;
  const busyRef = useRef(busy);
  busyRef.current = busy;

  useEffect(() => {
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    // Falls back to ✕ when the content has nothing enabled to focus (loading, or every control disabled).
    const first =
      panelRef.current?.querySelector<HTMLElement>(
        "[data-autofocus], textarea:not(:disabled), input:not(:disabled), button:not([data-close]):not(:disabled)",
      ) ?? panelRef.current?.querySelector<HTMLElement>("[data-close]");
    first?.focus();
    const me = Symbol("dialog");
    openDialogs.push(me);
    // Everything else in the body goes inert (no focus, no clicks, hidden from screen readers),
    // except this dialog and the toast region, which has to stay readable above it (task 055).
    const inerted: Element[] = [];
    for (const el of Array.from(document.body.children)) {
      if (
        el === backdropRef.current ||
        el.hasAttribute("data-toast-region") ||
        el.hasAttribute("inert")
      )
        continue;
      el.setAttribute("inert", "");
      inerted.push(el);
    }
    const onKey = (e: KeyboardEvent) => {
      if (openDialogs.at(-1) !== me) return;
      if (e.key === "Escape") {
        if (!busyRef.current) onCloseRef.current();
        return;
      }
      if (e.key !== "Tab" || !panelRef.current) return;
      // Tab and Shift+Tab cycle inside the panel.
      const items = Array.from(panelRef.current.querySelectorAll<HTMLElement>(FOCUSABLE));
      if (items.length === 0) {
        e.preventDefault();
        return;
      }
      const first = items.at(0);
      const last = items.at(-1);
      if (!first || !last) return;
      const active = document.activeElement;
      if (!panelRef.current.contains(active)) {
        e.preventDefault();
        (e.shiftKey ? last : first).focus();
      } else if (e.shiftKey && active === first) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && active === last) {
        e.preventDefault();
        first.focus();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
      for (const el of inerted) el.removeAttribute("inert");
      openDialogs.splice(openDialogs.indexOf(me), 1);
      previous?.focus();
    };
  }, []);

  // In the body, not where it is used: a parent with position: fixed (the pinned
  // check-in bar) would otherwise trap it under the bottom menu.
  return createPortal(
    // Esc and ✕ are the keyboard ways to close; a backdrop click is only a pointer shortcut.
    // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions
    <div
      ref={backdropRef}
      className="fixed inset-0 z-50 flex animate-fade items-end justify-center bg-ink/50 md:items-center md:p-4"
      onClick={(e) => {
        if (closeOnBackdrop && !busy && e.target === e.currentTarget) onClose();
      }}
    >
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        className={cn(
          "flex max-h-[90dvh] w-full flex-col gap-4 overflow-y-auto rounded-t-card bg-card p-6 shadow-pop md:max-w-md md:rounded-card",
          // M7 (PRD 7.1): slides up as a sheet on phones, scales in when centred; only fades under reduced motion.
          reduced ? "animate-fade" : "animate-sheet-in md:animate-dialog-in",
          className,
        )}
      >
        <div className="flex items-start justify-between gap-3">
          <div className="flex min-w-0 flex-col gap-1">
            {icon ? (
              <span aria-hidden="true" className="mb-1 text-[40px] leading-none">
                {icon}
              </span>
            ) : null}
            <h2 id={titleId} className="m-0 text-xl font-extrabold">
              {title}
            </h2>
            {description ? <div className="text-sm text-muted-strong">{description}</div> : null}
          </div>
          {hideClose ? null : (
            <button
              type="button"
              data-close
              aria-label="ปิด"
              disabled={busy}
              onClick={onClose}
              className="flex size-touch shrink-0 items-center justify-center rounded-full text-lg text-muted hover:bg-subtle disabled:opacity-40"
            >
              ✕
            </button>
          )}
        </div>
        {children}
      </div>
    </div>,
    document.body,
  );
}
