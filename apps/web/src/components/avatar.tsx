import { cva, type VariantProps } from "class-variance-authority";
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
};

/** Profile picture, or the first letter of the name in a colored circle (F2 AC4). */
export function Avatar({ name, src, size, className }: AvatarProps) {
  if (src) {
    return (
      <img
        src={src}
        alt={name}
        className={cn(avatarVariants({ size }), "object-cover", className)}
      />
    );
  }
  return (
    <span
      role="img"
      aria-label={name}
      className={cn(avatarVariants({ size }), PALETTE[paletteIndexOf(name)], className)}
    >
      {initialOf(name)}
    </span>
  );
}
