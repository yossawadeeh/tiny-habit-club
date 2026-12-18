import { useEffect, useId, useRef, useState, type CSSProperties } from "react";
import { Bump } from "@/components/bump";
import { useFreshKeys } from "@/hooks/use-fresh-keys";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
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

/** Width of the five choices (5 × 44px, 4 gaps of 4px, 2 × 6px padding) and the room to keep from the screen's edge. */
const MENU_WIDTH = 248;
const MENU_ROOM = 72;
const EDGE = 8;

/**
 * Where the choices open: fixed to the screen, above ＋ and kept inside the
 * screen, or below it when there is no room above (a scrolling feed would
 * cut off a menu that is positioned inside it).
 */
function popupPlacement(anchor: DOMRect, width: number, room: number, gap: number): CSSProperties {
  const left = Math.max(EDGE, Math.min(anchor.left, window.innerWidth - width - EDGE));
  return anchor.top >= room
    ? { left, bottom: window.innerHeight - anchor.top + gap }
    : { left, top: anchor.bottom + gap };
}

const menuPlacement = (plus: DOMRect) => popupPlacement(plus, MENU_WIDTH, MENU_ROOM, EDGE);
/** Who gave it: a short line, up to 224px wide (max-w-56). */
const whoPlacement = (chip: DOMRect) => popupPlacement(chip, 224, 48, 4);

const PILL =
  "inline-flex min-h-touch min-w-touch cursor-pointer items-center justify-center rounded-full border-0 px-3 py-1 text-sm font-bold";

/**
 * A check-in's reactions (Look D club.dc.html, interactions.dc.html): a chip
 * "🔥 2" per emoji that somebody gave, dark when it is mine, and ＋ that opens
 * the five choices above it (PRD 6.2). Pressing my own chip or emoji again
 * takes it back (US-8.1 AC3). Hovering or focusing a chip, or holding a finger
 * on it, lists who gave it (AC6).
 */
export function ReactionBar({ reactions, myReaction, onReact }: ReactionBarProps) {
  const [picking, setPicking] = useState<CSSProperties | null>(null);
  const plus = useRef<HTMLButtonElement>(null);
  const root = useRef<HTMLDivElement>(null);
  const menuId = useId();
  // M5 (PRD 7.1): an emoji nobody had given before pops in; opening the page does not.
  const fresh = useFreshKeys(reactions.map((g) => g.emoji));

  const close = (refocus: boolean) => {
    setPicking(null);
    if (refocus) plus.current?.focus();
  };

  // Escape, or pressing outside, closes the choices.
  const isPicking = picking !== null;
  useEffect(() => {
    if (!isPicking) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        setPicking(null);
        plus.current?.focus();
      }
    };
    const onDown = (e: PointerEvent) => {
      if (e.target instanceof Node && !root.current?.contains(e.target)) setPicking(null);
    };
    // The choices are fixed to the screen: follow ＋ when the page moves.
    const onMove = () => {
      if (plus.current) setPicking(menuPlacement(plus.current.getBoundingClientRect()));
    };
    // Capture: a dialog behind this also listens for Escape, and must not close with it.
    window.addEventListener("keydown", onKey, true);
    window.addEventListener("pointerdown", onDown);
    window.addEventListener("scroll", onMove, true);
    window.addEventListener("resize", onMove);
    return () => {
      window.removeEventListener("keydown", onKey, true);
      window.removeEventListener("pointerdown", onDown);
      window.removeEventListener("scroll", onMove, true);
      window.removeEventListener("resize", onMove);
    };
  }, [isPicking]);

  return (
    <div ref={root} className="relative flex flex-wrap items-center gap-1.5">
      {reactions.map((g) => (
        <ReactionChip
          key={g.emoji}
          group={g}
          mine={g.emoji === myReaction}
          isNew={fresh.has(g.emoji)}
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
        aria-expanded={isPicking}
        aria-controls={isPicking ? menuId : undefined}
        className={cn(
          PILL,
          "border-[1.5px] border-dashed border-line bg-card text-muted hover:text-ink",
          isPicking && "border-solid border-ink-strong text-ink",
        )}
        onClick={(e) => {
          // Read before setting: currentTarget is gone once React runs the updater.
          const placement = menuPlacement(e.currentTarget.getBoundingClientRect());
          setPicking((p) => (p ? null : placement));
        }}
      >
        ＋
      </button>
      {picking ? (
        <div
          id={menuId}
          role="menu"
          aria-label="เลือก Reaction"
          tabIndex={-1}
          style={picking}
          // A menu is walked with the arrow keys (Tab works too).
          onKeyDown={(e) => {
            const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
            if (step === undefined) return;
            e.preventDefault();
            const items = [
              ...e.currentTarget.querySelectorAll<HTMLElement>("[role=menuitemradio]"),
            ];
            const at = items.findIndex((b) => b === document.activeElement);
            items[(at + step + items.length) % items.length]?.focus();
          }}
          className="fixed z-[60] flex animate-menu-in gap-1 rounded-full bg-card p-1.5 shadow-pop motion-reduce:animate-fade"
        >
          {REACTION_EMOJIS.map((emoji) => (
            <button
              key={emoji}
              type="button"
              role="menuitemradio"
              aria-checked={emoji === myReaction}
              aria-label={REACTION_LABEL[emoji]}
              // eslint-disable-next-line jsx-a11y/no-autofocus
              autoFocus={emoji === (myReaction ?? REACTION_EMOJIS[0])}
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
  /** First time this emoji is on the check-in while it is open. */
  isNew: boolean;
  onPress: () => void;
}

function ReactionChip({ group, mine, isNew, onPress }: ReactionChipProps) {
  const reduced = useReducedMotion();
  // Where the who-gave-it list is, while it is shown.
  const [who, setWho] = useState<CSSProperties | null>(null);
  const whoId = useId();
  const chipButton = useRef<HTMLButtonElement>(null);
  const timer = useRef<number | undefined>(undefined);
  // Hides a list opened by a long press: not the press timer, which letting go cancels.
  const hideTimer = useRef<number | undefined>(undefined);
  const longPressed = useRef(false);
  const names = reactorNames(group.members);

  useEffect(
    () => () => {
      window.clearTimeout(timer.current);
      window.clearTimeout(hideTimer.current);
    },
    [],
  );

  // A long press stays open for a while, closed by the next touch elsewhere.
  const showing = who !== null;
  useEffect(() => {
    if (!showing) return;
    const hide = () => {
      setWho(null);
    };
    // The list is fixed to the screen: follow the chip when the page moves.
    const follow = () => {
      if (chipButton.current) setWho(whoPlacement(chipButton.current.getBoundingClientRect()));
    };
    const onDown = (e: PointerEvent) => {
      if (
        !(e.target instanceof Element) ||
        !e.target.closest(`[data-reaction-chip="${group.emoji}"]`)
      )
        hide();
    };
    window.addEventListener("pointerdown", onDown);
    window.addEventListener("scroll", follow, true);
    window.addEventListener("resize", follow);
    return () => {
      window.removeEventListener("pointerdown", onDown);
      window.removeEventListener("scroll", follow, true);
      window.removeEventListener("resize", follow);
    };
  }, [showing, group.emoji]);

  const cancelPress = () => {
    window.clearTimeout(timer.current);
  };

  return (
    <span
      data-reaction-chip={group.emoji}
      className={cn("relative inline-flex", isNew && !reduced && "animate-pop")}
    >
      <button
        ref={chipButton}
        type="button"
        aria-pressed={mine}
        aria-label={`${group.emoji} ${String(group.count)} คน: ${names}${mine ? " (กดอีกครั้งเพื่อยกเลิก)" : ""}`}
        aria-describedby={showing ? whoId : undefined}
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
          if (e.pointerType === "mouse")
            setWho(whoPlacement(e.currentTarget.getBoundingClientRect()));
        }}
        onPointerLeave={(e) => {
          cancelPress();
          if (e.pointerType === "mouse") setWho(null);
        }}
        onFocus={(e) => {
          // Keyboard focus shows it too; a pressed chip keeps focus without needing it.
          if (e.currentTarget.matches(":focus-visible"))
            setWho(whoPlacement(e.currentTarget.getBoundingClientRect()));
        }}
        onBlur={() => {
          setWho(null);
        }}
        onPointerDown={(e) => {
          longPressed.current = false;
          if (e.pointerType === "mouse") return;
          cancelPress();
          const chip = e.currentTarget;
          timer.current = window.setTimeout(() => {
            longPressed.current = true;
            setWho(whoPlacement(chip.getBoundingClientRect()));
            window.clearTimeout(hideTimer.current);
            hideTimer.current = window.setTimeout(() => {
              setWho(null);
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
        <Bump value={group.count} animation="pop">
          {group.emoji}
        </Bump>{" "}
        <Bump value={group.count}>{group.count}</Bump>
      </button>
      {who ? (
        <span
          id={whoId}
          role="tooltip"
          style={who}
          className="fixed z-[60] w-max max-w-56 animate-fade rounded-input bg-ink-strong px-3 py-1.5 text-xs font-bold break-words text-white shadow-pop"
        >
          {group.emoji} {names}
        </span>
      ) : null}
    </span>
  );
}
