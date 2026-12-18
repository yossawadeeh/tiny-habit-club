import { clsx, type ClassValue } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";

// Teach tailwind-merge our custom `--spacing-touch` (main.css), so `min-h-touch`
// and a later `min-h-12` count as the same property and the later one wins (task 030).
// Same for our `--radius-*` tokens, so `rounded-card` and `rounded-full` replace each other (task 051).
// And our `--text-note` / `--text-fine` sizes (14px on phones, PRD 7.2), so `text-note` is a font size
// that `text-sm` replaces, and not mistaken for a text colour that would drop `text-muted` (task 045).
const twMerge = extendTailwindMerge({
  extend: {
    theme: {
      spacing: ["touch"],
      radius: ["input", "panel", "card", "frame"],
      text: ["note", "fine"],
    },
  },
});

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
