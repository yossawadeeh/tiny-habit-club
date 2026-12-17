import { useEffect, useId, useRef, useState } from "react";
import { cn } from "@/lib/utils";
import type { ReactionGroup } from "../api/activity-api";
import { REACTION_EMOJIS, REACTION_LABEL, reactorNames } from "../utils/reactions";

export interface ReactionBarProps {
  reactions: ReactionGroup[];
  /** The emoji I gave, null = none. */
  myReaction: string | null;
  /** Called with the emoji pressed; the one I already gave is pressed again to take it back. */
  onReact: (emoji: string | null) => void;
}

/** How long a finger must stay on a chip to see who gave it (a tap reacts). */
export const LONG_PRESS_MS = 450;
/** A who-gave-it list opened by a long press stays this long. */
const WHO_SHOWN_MS = 4000;

const PILL =
  "inline-flex min-h-[34px] cursor-pointer items-center rounded-full border-0 px-3 py-1 text-sm font-bold";

/**
 * A check-in's reactions (Look D club.dc.html, interactions.dc.html): a chip
 * "🔥 2" per emoji that somebody gave, dark when it is mine, and ＋ that opens
 * the five choices above it (PRD 6.2). Pressing my own chip or emoji again
 * takes it back (US-8.1 AC3). Hovering or focusing a chip, or holding a finger
 * on it, lists who gave it (AC6).
 */
export function ReactionBar({ reactions, myReaction, onReact }: ReactionBarProps) {
  const [picking, setPicking] = useState(false);
  const plus = useRef<HTMLButtonElement>(null);
  const root = useRef<HTMLDivElement>(null);
  const menuId = useId();

  const close = (refocus: boolean) => {
    setPicking(false);
    if (refocus) plus.current?.focus();
  };

  // Escape, or pressing outside, closes the choices.
  useEffect(() => {
    if (!picking) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        setPicking(false);
        plus.current?.focus();
      }
    };
    const onDown = (e: PointerEvent) => {
      if (e.target instanceof Node && !root.current?.contains(e.target)) setPicking(false);
    };
    // Capture: a dialog behind this also listens for Escape, and must not close with it.
    window.addEventListener("keydown", onKey, true);
    window.addEventListener("pointerdown", onDown);
    return () => {
      window.removeEventListener("keydown", onKey, true);
      window.removeEventListener("pointerdown", onDown);
    };
  }, [picking]);

  return (
    <div ref={root} className="relative flex flex-wrap items-center gap-1.5">
      {reactions.map((g) => (
        <ReactionChip
          key={g.emoji}
          group={g}
          mine={g.emoji === myReaction}
          onPress={() => {
            onReact(g.emoji === myReaction ? null : g.emoji);
          }}
        />
      ))}
      <button
        ref={plus}
        type="button"
        aria-label="เพิ่ม Reaction"
        aria-haspopup="menu"
        aria-expanded={picking}
        aria-controls={picking ? menuId : undefined}
        className={cn(
          PILL,
          "border-[1.5px] border-dashed border-line bg-card text-muted hover:text-ink",
          picking && "border-solid border-ink-strong text-ink",
        )}
        onClick={() => {
          setPicking((p) => !p);
        }}
      >
        ＋
      </button>
      {picking ? (
        <div
          id={menuId}
          role="menu"
          aria-label="เลือก Reaction"
          className="absolute bottom-full left-0 z-10 mb-2 flex gap-1 rounded-full bg-card p-1.5 shadow-pop"
        >
          {REACTION_EMOJIS.map((emoji, i) => (
            <button
              key={emoji}
              type="button"
              role="menuitemradio"
              aria-checked={emoji === myReaction}
              aria-label={REACTION_LABEL[emoji]}
              // eslint-disable-next-line jsx-a11y/no-autofocus
              autoFocus={i === 0}
              className={cn(
                "flex size-11 cursor-pointer items-center justify-center rounded-full border-0 bg-transparent text-2xl hover:bg-subtle",
                emoji === myReaction && "scale-110 bg-sun",
              )}
              onClick={() => {
                onReact(emoji === myReaction ? null : emoji);
                close(true);
              }}
            >
              {emoji}
            </button>
          ))}
        </div>
      ) : null}
    </div>
  );
}

interface ReactionChipProps {
  group: ReactionGroup;
  mine: boolean;
  onPress: () => void;
}

function ReactionChip({ group, mine, onPress }: ReactionChipProps) {
  const [who, setWho] = useState(false);
  const whoId = useId();
  const timer = useRef<number | undefined>(undefined);
  const longPressed = useRef(false);
  const names = reactorNames(group.members);

  useEffect(
    () => () => {
      window.clearTimeout(timer.current);
    },
    [],
  );

  // A long press stays open for a while, closed by the next touch elsewhere.
  useEffect(() => {
    if (!who) return;
    const onDown = (e: PointerEvent) => {
      if (
        !(e.target instanceof Element) ||
        !e.target.closest(`[data-reaction-chip="${group.emoji}"]`)
      )
        setWho(false);
    };
    window.addEventListener("pointerdown", onDown);
    return () => {
      window.removeEventListener("pointerdown", onDown);
    };
  }, [who, group.emoji]);

  const cancelPress = () => {
    window.clearTimeout(timer.current);
  };

  return (
    <span data-reaction-chip={group.emoji} className="relative inline-flex">
      <button
        type="button"
        aria-pressed={mine}
        aria-label={`${group.emoji} ${String(group.count)} คน: ${names}${mine ? " (กดอีกครั้งเพื่อยกเลิก)" : ""}`}
        aria-describedby={who ? whoId : undefined}
        className={cn(
          PILL,
          mine ? "bg-ink-strong text-white" : "bg-subtle text-ink",
          "touch-manipulation select-none",
        )}
        onClick={() => {
          // The release of a long press is not a tap.
          if (longPressed.current) {
            longPressed.current = false;
            return;
          }
          onPress();
        }}
        onPointerEnter={(e) => {
          if (e.pointerType === "mouse") setWho(true);
        }}
        onPointerLeave={(e) => {
          cancelPress();
          if (e.pointerType === "mouse") setWho(false);
        }}
        onFocus={(e) => {
          // Keyboard focus shows it too; a pressed chip keeps focus without needing it.
          if (e.currentTarget.matches(":focus-visible")) setWho(true);
        }}
        onBlur={() => {
          setWho(false);
        }}
        onPointerDown={(e) => {
          longPressed.current = false;
          if (e.pointerType === "mouse") return;
          cancelPress();
          timer.current = window.setTimeout(() => {
            longPressed.current = true;
            setWho(true);
            timer.current = window.setTimeout(() => {
              setWho(false);
            }, WHO_SHOWN_MS);
          }, LONG_PRESS_MS);
        }}
        onPointerUp={cancelPress}
        onPointerCancel={cancelPress}
        // A long press on a phone would open its own menu.
        onContextMenu={(e) => {
          if (longPressed.current) e.preventDefault();
        }}
      >
        {group.emoji} {group.count}
      </button>
      {who ? (
        <span
          id={whoId}
          role="tooltip"
          className="absolute bottom-full left-0 z-10 mb-1 w-max max-w-56 rounded-input bg-ink-strong px-3 py-1.5 text-xs font-bold break-words text-white shadow-pop"
        >
          {group.emoji} {names}
        </span>
      ) : null}
    </span>
  );
}
