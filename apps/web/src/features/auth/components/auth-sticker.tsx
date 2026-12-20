import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";

export interface AuthStickerProps {
  emoji: string;
  text: string;
  /** Where it sits (it is absolutely placed by the panel it is in). */
  className: string;
  /** Milliseconds before it floats in. */
  delayMs?: number;
}

/**
 * A little example chip beside the sign-in and sign-up forms (PRD 7.1 M13): it floats in, then
 * bobs gently. Phones and tablets under 768px do not get it, so it never crowds the form.
 * Hidden from screen readers and never takes a tap; under reduced motion it just sits there.
 */
export function AuthSticker({ emoji, text, className, delayMs = 0 }: AuthStickerProps) {
  const reduced = useReducedMotion();
  return (
    <span
      aria-hidden="true"
      data-decor="sticker"
      className={cn(
        "pointer-events-none absolute hidden items-center gap-2 rounded-full bg-card px-4 py-2 text-sm font-bold whitespace-nowrap text-ink shadow-pop select-none md:inline-flex",
        className,
        !reduced && "animate-card",
      )}
      style={reduced ? undefined : { animationDelay: `${String(delayMs)}ms` }}
    >
      <span>{emoji}</span>
      <span>{text}</span>
    </span>
  );
}
