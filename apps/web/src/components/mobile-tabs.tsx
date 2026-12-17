import { type KeyboardEvent } from "react";
import { cn } from "@/lib/utils";

export interface MobileTab<T extends string> {
  id: T;
  label: string;
  /** id of the element the tab shows. */
  panelId: string;
}

export interface MobileTabsProps<T extends string> {
  label: string;
  tabs: MobileTab<T>[];
  value: T;
  onChange: (id: T) => void;
}

/**
 * Segmented tabs for phones (PRD 6.1, Look D mobile-club.dc.html): hidden from
 * md up, where every panel shows side by side. Arrow keys move between tabs.
 */
export function MobileTabs<T extends string>({ label, tabs, value, onChange }: MobileTabsProps<T>) {
  const onKeyDown = (e: KeyboardEvent<HTMLButtonElement>) => {
    if (e.key !== "ArrowRight" && e.key !== "ArrowLeft") return;
    const i = tabs.findIndex((t) => t.id === value);
    const next = tabs[(i + (e.key === "ArrowRight" ? 1 : tabs.length - 1)) % tabs.length];
    e.preventDefault();
    onChange(next.id);
    document.getElementById(`tab-${next.panelId}`)?.focus();
  };
  return (
    <div
      role="tablist"
      aria-label={label}
      className="grid auto-cols-fr grid-flow-col rounded-[14px] bg-line-soft p-1 md:hidden"
    >
      {tabs.map((t) => {
        const selected = t.id === value;
        return (
          <button
            key={t.id}
            id={`tab-${t.panelId}`}
            type="button"
            role="tab"
            aria-selected={selected}
            aria-controls={t.panelId}
            tabIndex={selected ? 0 : -1}
            className={cn(
              "min-h-touch cursor-pointer rounded-[11px] border-0 text-sm font-bold",
              selected ? "bg-card font-extrabold text-ink" : "bg-transparent text-muted",
            )}
            onKeyDown={onKeyDown}
            onClick={() => {
              onChange(t.id);
            }}
          >
            {t.label}
          </button>
        );
      })}
    </div>
  );
}
