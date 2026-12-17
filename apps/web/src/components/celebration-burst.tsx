import { useReducedMotion } from "@/hooks/use-reduced-motion";

const PIECES = ["🎉", "✨", "🔥", "🎊", "✨"] as const;

/** Each piece rises for this long, starting STAGGER_MS after the one before. */
export const RISE_MS = 900;
export const STAGGER_MS = 70;
/** The last piece ends by now: the celebration stays within 1.2 seconds (PRD 7.1). */
export const BURST_MS = RISE_MS + (PIECES.length - 1) * STAGGER_MS;

/**
 * 🎉 and friends floating up from the parent for about a second (PRD 7.1 M1,
 * Look D motion.dc.html). The parent must be `relative`. Decoration only:
 * hidden from screen readers and clicks, and absent under reduced motion.
 */
export function CelebrationBurst() {
  const reduced = useReducedMotion();
  if (reduced) return null;
  return (
    <span
      data-testid="celebration-burst"
      aria-hidden="true"
      className="pointer-events-none absolute inset-x-0 bottom-3"
    >
      {PIECES.map((emoji, i) => (
        <span
          // The pieces never change, so their position is a stable key.
          key={i}
          className="absolute bottom-0 animate-rise text-2xl opacity-0"
          style={{
            left: `${String(12 + i * 18)}%`,
            animationDelay: `${String(i * STAGGER_MS)}ms`,
            animationDuration: `${String(RISE_MS)}ms`,
          }}
        >
          {emoji}
        </span>
      ))}
    </span>
  );
}
