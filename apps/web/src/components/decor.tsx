import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";

const MOTION = {
  /** A flower: floats around and turns slowly (M8). */
  bloom: "animate-bloom",
  /** A leaf: rocks side to side (M8). */
  sway: "animate-sway",
  /** A sparkle: grows and fades in turn (M8). */
  twinkle: "animate-twinkle",
  /** A flame: leans and breathes (M8). */
  flicker: "animate-flicker",
  /** A picture: bobs up and down (M9). */
  float: "animate-float",
} as const;

export interface DecorProps {
  emoji: string;
  motion: keyof typeof MOTION;
  /** Position, size and opacity (it is absolutely placed by the section it sits in). */
  className: string;
  /** Seconds into its loop it starts at, so neighbours are out of step. */
  offset?: number;
  /** Turn the other way round. */
  reverse?: boolean;
}

/**
 * A decoration (landing M8, login/register M13, home M14: PRD 7.1): hidden from screen readers,
 * never takes a tap, and under reduced motion it stays where it is without any animation class.
 */
export function Decor({ emoji, motion, className, offset = 0, reverse = false }: DecorProps) {
  const reduced = useReducedMotion();
  return (
    <span
      aria-hidden="true"
      data-decor={motion}
      className={cn(
        "pointer-events-none absolute leading-none select-none",
        className,
        !reduced && MOTION[motion],
      )}
      style={
        reduced
          ? undefined
          : {
              animationDelay: `${String(-offset)}s`,
              animationDirection: reverse ? "normal, reverse" : undefined,
            }
      }
    >
      {emoji}
    </span>
  );
}
