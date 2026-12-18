import { typingText } from "../utils/typing";

/**
 * "✍️ ต้นกำลังพิมพ์…" under the chat room (Look D club.dc.html, US-10.1 AC10).
 * The line is always there, empty when nobody types, so the room doesn't jump
 * and a screen reader hears it change (aria-live). The ellipsis is static:
 * nothing moves, so there is nothing for reduced motion to switch off.
 */
export function TypingIndicator({ names }: { names: readonly (string | undefined)[] }) {
  const text = typingText(names);
  return (
    <p aria-live="polite" className="m-0 min-h-4 text-xs italic text-muted">
      {text === null ? null : (
        <>
          <span aria-hidden="true">✍️</span> {text}
        </>
      )}
    </p>
  );
}
