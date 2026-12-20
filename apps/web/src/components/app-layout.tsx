import { useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { NavLink, Link, useLocation } from "react-router-dom";
import { NAV_LABEL } from "@/lib/nav-label";
import { cn } from "@/lib/utils";
import { buttonVariants } from "@/components/button";
import { useKeyboardScroll } from "@/hooks/use-keyboard-scroll";

export interface AppLayoutProps {
  children: ReactNode;
  /** Club list for the desktop sidebar ("CLUB ของฉัน"). Filled in by task 008. */
  clubNav?: ReactNode;
  /** Account button at the bottom of the sidebar. Filled in by task 006. */
  accountSlot?: ReactNode;
  /**
   * The phone's "👤 บัญชี" sheet (PRD 7.2: opens as a bottom sheet from the bottom bar).
   * Without it the button links to /account.
   */
  accountSheet?: (close: () => void) => ReactNode;
}

const navItem =
  "flex min-h-touch shrink-0 items-center gap-2.5 rounded-[14px] px-3 py-2.5 text-[15px] text-ink-strong no-underline hover:bg-subtle hover:text-ink-strong max-[1199px]:justify-center max-[1199px]:px-0";

/**
 * Signed-in app frame (PRD 6.1, 7.2):
 * - Tablet and desktop (≥768px) are an app shell ([C #69]): the grey canvas is as tall as the
 *   window and does not scroll, the frame is the window minus the 36px grey margin top and
 *   bottom, and only <main> scrolls. So the frame, its corners and shadow stay still and the
 *   sidebar fills the frame: create + account are always at its bottom (task 067's promise,
 *   without `position: sticky`). No transform, filter or will-change on the shell: a `fixed`
 *   child (dialogs, toasts) stays relative to the window.
 * - Desktop (≥1200px): the sidebar is full — logo, home, "CLUB ของฉัน" (scrolls by itself).
 * - Tablet (768–1199px): the same sidebar collapsed to icons and emoji.
 * - Mobile (<768px): the window scrolls; no sidebar; bottom bar with 3 buttons — home / create
 *   club / account.
 */
export function AppLayout({ children, clubNav, accountSlot, accountSheet }: AppLayoutProps) {
  const [sheetOpen, setSheetOpen] = useState(false);
  const { pathname } = useLocation();
  const main = useRef<HTMLElement>(null);
  // PageDown, Space and the like reach the content box (the window no longer scrolls)
  useKeyboardScroll(main);
  // A new page (or another club) starts at the top of the content. Only the path counts:
  // a query or hash change keeps the place. On a phone main does not scroll, so this is a no-op there.
  useLayoutEffect(() => {
    if (main.current) main.current.scrollTop = 0;
  }, [pathname]);
  return (
    <div className="min-h-dvh bg-canvas md:h-dvh md:overflow-hidden md:px-6 md:py-9">
      <div className="mx-auto flex min-h-dvh max-w-[1360px] gap-5 bg-surface md:h-[calc(100dvh-72px)] md:min-h-0 md:rounded-frame md:p-3.5 md:shadow-frame">
        {/* The column is as tall as the frame and the nav fills it. The nav is a layer above the
            content (z-20): a lifted card (hover = a transform) is painted later in the page and would
            otherwise cover the account menu, which opens upward and reaches over the content. */}
        <div className="hidden w-[76px] shrink-0 md:flex md:flex-col min-[1200px]:w-[230px]">
          <nav
            aria-label="เมนูหลัก"
            className="relative z-20 flex flex-col gap-7 rounded-[20px] bg-card px-2.5 py-6 md:min-h-0 md:flex-1 min-[1200px]:px-4"
          >
            <Link
              to="/home"
              className="flex min-h-touch shrink-0 items-center gap-2.5 px-2 text-ink no-underline hover:text-ink max-[1199px]:justify-center max-[1199px]:px-0"
            >
              <span
                aria-hidden="true"
                className="flex size-[34px] items-center justify-center rounded-[11px] bg-sun text-lg"
              >
                🌱
              </span>
              <span className={cn("text-lg font-extrabold", NAV_LABEL)}>Tiny Habit</span>
            </Link>
            <NavLink
              to="/home"
              className={({ isActive }) => cn(navItem, isActive && "bg-brand-soft font-bold")}
            >
              <span aria-hidden="true">🏠</span>
              <span className={NAV_LABEL}>หน้าแรก</span>
            </NavLink>
            <div className="flex min-h-0 flex-1 flex-col gap-1.5">
              <span className={cn("px-3 text-xs tracking-[0.06em] text-muted", NAV_LABEL)}>
                CLUB ของฉัน
              </span>
              <div
                data-testid="sidebar-club-list"
                className="flex min-h-0 flex-1 flex-col gap-1.5 overflow-y-auto pr-1"
              >
                {clubNav}
              </div>
            </div>
            <div className="mt-auto flex shrink-0 flex-col gap-2.5 border-t-[1.5px] border-dashed border-line pt-3.5">
              <Link
                to="/clubs/new"
                className={cn(
                  buttonVariants({ intent: "primary", size: "md", block: true }),
                  "max-[1199px]:px-0",
                )}
              >
                <span aria-hidden="true">＋</span>
                <span className={NAV_LABEL}>สร้าง Club ใหม่</span>
              </Link>
              {accountSlot}
            </div>
          </nav>
        </div>

        <main
          ref={main}
          // md:relative: a sr-only (absolute) child belongs to this box, so it scrolls and is clipped here, not
          // against the window (it would make the window itself scrollable and the frame slide away).
          className="flex min-w-0 flex-1 flex-col gap-5 px-4 pt-5 pb-28 md:relative md:min-h-0 md:overflow-y-auto md:px-2.5 md:pt-[18px] md:pb-2.5 md:[scrollbar-color:var(--color-line)_transparent] md:[scrollbar-width:thin]"
        >
          {children}
        </main>
      </div>

      <nav
        aria-label="เมนูล่าง"
        className="fixed inset-x-0 bottom-0 z-40 grid grid-cols-3 border-t border-line bg-card pb-[env(safe-area-inset-bottom)] md:hidden"
      >
        <BottomItem to="/home" icon="🏠" label="หน้าแรก" />
        <BottomItem to="/clubs/new" icon="＋" label="สร้าง Club" />
        {accountSheet ? (
          <BottomItem
            icon="👤"
            label="บัญชี"
            active={pathname.startsWith("/account")}
            onClick={() => {
              setSheetOpen(true);
            }}
          />
        ) : (
          <BottomItem to="/account" icon="👤" label="บัญชี" />
        )}
      </nav>
      {accountSheet && sheetOpen
        ? accountSheet(() => {
            setSheetOpen(false);
          })
        : null}
    </div>
  );
}

const bottomItem =
  "flex min-h-14 flex-col items-center justify-center gap-0.5 text-xs font-semibold text-muted no-underline hover:text-ink";

type BottomItemProps = { icon: string; label: string } & (
  | { to: string; onClick?: never; active?: never }
  | { to?: never; onClick: () => void; active: boolean }
);

function BottomItem({ to, icon, label, onClick, active }: BottomItemProps) {
  const content = (
    <>
      <span aria-hidden="true" className="text-lg leading-none">
        {icon}
      </span>
      {label}
    </>
  );
  if (onClick) {
    return (
      <button
        type="button"
        aria-haspopup="dialog"
        onClick={onClick}
        className={cn(
          bottomItem,
          "cursor-pointer border-0 bg-transparent",
          active && "text-brand-link",
        )}
      >
        {content}
      </button>
    );
  }
  return (
    <NavLink
      to={to}
      end
      className={({ isActive }) => cn(bottomItem, isActive && "text-brand-link")}
    >
      {content}
    </NavLink>
  );
}
