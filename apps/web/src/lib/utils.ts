import { clsx, type ClassValue } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";

// Teach tailwind-merge our custom `--spacing-touch` (main.css), so `min-h-touch`
// and a later `min-h-12` count as the same property and the later one wins (task 030).
const twMerge = extendTailwindMerge({
  extend: { theme: { spacing: ["touch"] } },
});

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
