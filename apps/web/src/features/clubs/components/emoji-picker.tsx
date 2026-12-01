import { cn } from "@/lib/utils";
import { CLUB_EMOJIS } from "../utils/club-emojis";

export interface EmojiPickerProps {
  value: string;
  onChange: (emoji: string) => void;
}

/** One of the 20 club emoji; the activity name shows on hover/long-press (US-3.1 AC4.1). */
export function EmojiPicker({ value, onChange }: EmojiPickerProps) {
  return (
    <div
      role="radiogroup"
      aria-label="Emoji ประจำ Club"
      className="grid grid-cols-5 gap-2 sm:grid-cols-10"
    >
      {CLUB_EMOJIS.map((e) => {
        const on = e.emoji === value;
        return (
          <button
            key={e.emoji}
            type="button"
            role="radio"
            aria-checked={on}
            aria-label={e.label}
            title={e.label}
            onClick={() => {
              onChange(e.emoji);
            }}
            className={cn(
              "flex aspect-square min-h-touch items-center justify-center rounded-[14px] border-2 text-2xl",
              on ? "border-brand bg-sun" : "border-transparent bg-subtle hover:bg-line-soft",
            )}
          >
            {e.emoji}
          </button>
        );
      })}
    </div>
  );
}
