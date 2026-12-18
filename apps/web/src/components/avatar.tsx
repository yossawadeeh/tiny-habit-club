import { cva, type VariantProps } from "class-variance-authority";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";

const avatarVariants = cva(
  "inline-flex shrink-0 items-center justify-center overflow-hidden rounded-full font-extrabold",
  {
    variants: {
      size: { sm: "size-8 text-sm", md: "size-9 text-base", lg: "size-16 text-2xl" },
    },
    defaultVariants: { size: "md" },
  },
);

/** Background/text pairs from Look D's member avatars. */
const PALETTE = [
  "bg-peach text-brand-deep",
  "bg-success-soft text-success-ink",
  "bg-info-soft text-info-ink",
  "bg-sun text-warn-ink",
] as const;

/** Thai above/below vowels and tone marks that sit on a base consonant. */
const THAI_MARKS = /[\u0E31\u0E34-\u0E3A\u0E47-\u0E4E]/gu;

/**
 * First character of the name as Look D shows it: the base Thai letter
 * without vowel/tone marks ("ต้น" → "ต"), or a whole emoji ("🏃‍♀️").
 */
export function initialOf(name: string): string {
  const trimmed = name.trim();
  if (!trimmed) return "?";
  const segmenter = new Intl.Segmenter("th", { granularity: "grapheme" });
  const first = segmenter.segment(trimmed)[Symbol.iterator]().next().value?.segment ?? "?";
  return first.replace(THAI_MARKS, "") || first;
}

/** Stable color per name so a member keeps the same color everywhere. */
export function paletteIndexOf(name: string): number {
  let hash = 0;
  for (const ch of name) hash = (hash * 31 + (ch.codePointAt(0) ?? 0)) >>> 0;
  return hash % PALETTE.length;
}

export type AvatarProps = VariantProps<typeof avatarVariants> & {
  name: string;
  src?: string | null;
  className?: string;
  /** Online in the club being viewed: a green dot (US-11.1 AC2, Look D motion.dc.html). */
  online?: boolean;
  /** Came online just now: the dot blinks softly (PRD 7.1 M6). */
  justOnline?: boolean;
};

/** Profile picture, or the first letter of the name in a colored circle (F2 AC4). */
export function Avatar({
  name,
  src,
  size,
  className,
  online = false,
  justOnline = false,
}: AvatarProps) {
  const reduced = useReducedMotion();
  const label = online ? `${name} (ออนไลน์)` : name;
  const face = src ? (
    <img
      src={src}
      alt={label}
      className={cn(avatarVariants({ size }), "object-cover", online ? undefined : className)}
    />
  ) : (
    <span
      role="img"
      aria-label={label}
      className={cn(
        avatarVariants({ size }),
        PALETTE[paletteIndexOf(name)],
        online ? undefined : className,
      )}
    >
      {initialOf(name)}
    </span>
  );
  if (!online) return face;
  return (
    <span className={cn("relative inline-flex shrink-0", className)}>
      {face}
      <span
        aria-hidden="true"
        data-online-dot=""
        className={cn(
          "absolute -top-0.5 -right-0.5 size-3 rounded-full border-2 border-card bg-success",
          justOnline && !reduced && "animate-blink",
        )}
      />
    </span>
  );
}
