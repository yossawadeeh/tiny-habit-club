import { useCallback, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useMediaQuery } from "@/hooks/use-media-query";
import { inertOutside, trapTab } from "@/lib/modal";
import { cn } from "@/lib/utils";
import { unreadBadge, unreadLabel } from "../utils/unread";
import { ChatPanel, type ChatPanelProps } from "./chat-panel";

export interface ChatLauncherProps extends Omit<ChatPanelProps, "onClose" | "onUnreadChange"> {
  /** The phone's check-in button is pinned at the bottom: the 💬 button goes above it. */
  aboveCheckInBar?: boolean;
}

/**
 * Phones: right 16px, above the bottom menu (57px + safe area) and, while it
 * shows, the pinned check-in bar (84px: a 56px button with 14px around it).
 * From md up: 40px from the screen's corner (Look D LayoutD).
 */
const FAB =
  "fixed right-4 z-40 flex size-14 cursor-pointer items-center justify-center rounded-full border-0 bg-brand text-2xl text-white shadow-pop hover:bg-brand-link focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-ink md:right-10 md:bottom-10 md:size-[60px]";
const FAB_LOW = "max-md:bottom-[calc(57px+16px+env(safe-area-inset-bottom))]";
const FAB_HIGH = "max-md:bottom-[calc(57px+84px+16px+env(safe-area-inset-bottom))]";

/**
 * Phones: the whole screen, over the bottom menu (z-40) and under dialogs
 * (z-50) and toasts. From md up: 380×520 to the left of the button, bottom
 * edges lined up (Look D LayoutDOpen), never taller than the screen.
 */
const POPUP =
  "fixed z-[45] flex flex-col overflow-hidden bg-card max-md:inset-0 md:right-[116px] md:bottom-10 md:z-40 md:h-[min(520px,calc(100dvh-80px))] md:w-[380px] md:rounded-card md:border md:border-line md:shadow-pop";

/**
 * Chat on the club page as a floating 💬 button and a popup (US-10.1 AC12,
 * [C #65]). It starts closed on every load and club (the page remounts it per
 * club). The room stays mounted while closed, only hidden: it keeps receiving
 * on the page's socket (the page owns the connection and presence, task 039 /
 * 042), so opening shows the room as it is. The red dot counts others'
 * messages after my read marker, which is kept on this device across reloads
 * and logins (see ChatPanel). From md up the box is not modal; on a phone it is a full-screen
 * sheet that keeps the focus (and the page behind inert) until closed. Esc,
 * ✕ or the button close it; the cursor goes to the message box on opening
 * and back to the button on closing.
 */
export function ChatLauncher({ aboveCheckInBar = false, ...panel }: ChatLauncherProps) {
  const [open, setOpen] = useState(false);
  const [unread, setUnread] = useState({ count: 0, more: false });
  const wide = useMediaQuery("(min-width: 48rem)");
  const sheet = open && !wide;
  const root = useRef<HTMLDivElement>(null);
  const popup = useRef<HTMLDivElement>(null);
  const fab = useRef<HTMLButtonElement>(null);
  const wasOpen = useRef(false);

  useEffect(() => {
    if (open) {
      wasOpen.current = true;
      popup.current?.querySelector<HTMLElement>("#chat-input")?.focus();
    } else if (wasOpen.current) {
      wasOpen.current = false;
      fab.current?.focus();
    }
  }, [open]);

  // The phone's sheet is modal: the page behind goes inert and Tab stays inside.
  useEffect(() => {
    if (!sheet) return;
    // A dialog already open above stays usable (the screen narrowed under it).
    const undo = inertOutside(root.current, { spareModals: true });
    const onKey = (e: KeyboardEvent) => {
      // A dialog over the sheet makes it inert and owns Tab until it closes.
      if (!popup.current || root.current?.closest("[inert]")) return;
      trapTab(e, popup.current);
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
      undo();
    };
  }, [sheet]);

  const toggle = () => {
    setOpen(!open);
  };
  const close = useCallback(() => {
    setOpen(false);
  }, []);
  const onUnreadChange = useCallback((count: number, more: boolean) => {
    setUnread({ count, more });
  }, []);
  // While open everything is being read: no dot.
  const badge = open ? null : unreadBadge(unread.count, unread.more);
  const label = open ? "เปิดแชท" : unreadLabel(unread.count, unread.more);

  // In the body, like dialogs: no card or animation around it decides where
  // "fixed" is, and the phone's sheet can make the rest of the body inert.
  return createPortal(
    // Esc from anywhere inside (the button or the room) closes it.
    // eslint-disable-next-line jsx-a11y/no-static-element-interactions
    <div
      ref={root}
      data-chat-launcher
      onKeyDown={(e) => {
        if (e.key === "Escape" && open) {
          e.stopPropagation();
          close();
        }
      }}
    >
      <button
        ref={fab}
        type="button"
        aria-label={label}
        aria-expanded={open}
        aria-controls="club-chat-popup"
        onClick={toggle}
        className={cn(FAB, aboveCheckInBar ? FAB_HIGH : FAB_LOW)}
      >
        <span aria-hidden="true">💬</span>
        {badge ? (
          <span
            data-testid="chat-unread"
            aria-hidden="true"
            className="absolute -top-1 -right-1 flex h-6 min-w-6 items-center justify-center rounded-full bg-danger px-1.5 text-xs font-extrabold whitespace-nowrap text-white tabular-nums ring-2 ring-card"
          >
            {badge}
          </span>
        ) : null}
      </button>
      <div
        ref={popup}
        id="club-chat-popup"
        role="dialog"
        aria-modal={sheet ? true : undefined}
        aria-labelledby="chat-title"
        hidden={!open}
        className={POPUP}
      >
        <ChatPanel {...panel} open={open} onClose={close} onUnreadChange={onUnreadChange} />
      </div>
    </div>,
    document.body,
  );
}
