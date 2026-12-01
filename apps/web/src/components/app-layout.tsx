import { type ReactNode } from "react";
import { NavLink, Link } from "react-router-dom";
import { cn } from "@/lib/utils";
import { buttonVariants } from "@/components/button";

export interface AppLayoutProps {
  children: ReactNode;
  /** Club list for the desktop sidebar ("CLUB ของฉัน"). Filled in by issue 008. */
  clubNav?: ReactNode;
  /** Account button at the bottom of the sidebar. Filled in by issue 006. */
  accountSlot?: ReactNode;
}

const navItem =
  "flex min-h-touch items-center gap-2.5 rounded-[14px] px-3 py-2.5 text-[15px] text-ink-strong no-underline hover:bg-subtle hover:text-ink-strong";

/**
 * Signed-in app frame (PRD 6.1):
 * - Desktop (≥768px): fixed left sidebar — logo, home, "CLUB ของฉัน", create + account pinned at bottom.
 * - Mobile (<768px): no sidebar; bottom bar with 3 buttons — home / create club / account.
 */
export function AppLayout({ children, clubNav, accountSlot }: AppLayoutProps) {
  return (
    <div className="min-h-dvh bg-canvas md:px-6 md:py-9">
      <div className="mx-auto flex min-h-dvh max-w-[1360px] gap-5 bg-surface md:min-h-[calc(100dvh-72px)] md:rounded-frame md:p-3.5 md:shadow-frame">
        <nav
          aria-label="เมนูหลัก"
          className="hidden w-[230px] shrink-0 flex-col gap-7 rounded-[20px] bg-card px-4 py-6 md:flex"
        >
          <Link
            to="/home"
            className="flex items-center gap-2.5 px-2 text-ink no-underline hover:text-ink"
          >
            <span
              aria-hidden="true"
              className="flex size-[34px] items-center justify-center rounded-[11px] bg-sun text-lg"
            >
              🌱
            </span>
            <span className="text-lg font-extrabold">Tiny Habit</span>
          </Link>
          <NavLink
            to="/home"
            className={({ isActive }) => cn(navItem, isActive && "bg-brand-soft font-bold")}
          >
            🏠 หน้าแรก
          </NavLink>
          <div className="flex min-h-0 flex-col gap-1.5">
            <span className="px-3 text-xs tracking-[0.06em] text-muted">CLUB ของฉัน</span>
            <div className="flex max-h-[236px] flex-col gap-1.5 overflow-y-auto pr-1">
              {clubNav}
            </div>
          </div>
          <div className="mt-auto flex flex-col gap-2.5 border-t-[1.5px] border-dashed border-line pt-3.5">
            <Link
              to="/clubs/new"
              className={buttonVariants({ intent: "primary", size: "md", block: true })}
            >
              ＋ สร้าง Club ใหม่
            </Link>
            {accountSlot}
          </div>
        </nav>

        <main className="flex min-w-0 flex-1 flex-col gap-5 px-4 pt-5 pb-28 md:px-2.5 md:pt-[18px] md:pb-2.5">
          {children}
        </main>
      </div>

      <nav
        aria-label="เมนูล่าง"
        className="fixed inset-x-0 bottom-0 z-40 grid grid-cols-3 border-t border-line bg-card pb-[env(safe-area-inset-bottom)] md:hidden"
      >
        <BottomItem to="/home" icon="🏠" label="หน้าแรก" />
        <BottomItem to="/clubs/new" icon="＋" label="สร้าง Club" />
        <BottomItem to="/account" icon="👤" label="บัญชี" />
      </nav>
    </div>
  );
}

function BottomItem({ to, icon, label }: { to: string; icon: string; label: string }) {
  return (
    <NavLink
      to={to}
      end
      className={({ isActive }) =>
        cn(
          "flex min-h-14 flex-col items-center justify-center gap-0.5 text-xs font-semibold text-muted no-underline hover:text-ink",
          isActive && "text-brand-link",
        )
      }
    >
      <span aria-hidden="true" className="text-lg leading-none">
        {icon}
      </span>
      {label}
    </NavLink>
  );
}
