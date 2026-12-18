import { charCount, trimText } from "@/lib/text";

/** A message is 1–1,000 characters after trimming, counted like the API (US-10.1 AC2). */
export const CHAT_MAX_CHARS = 1000;

/**
 * Also at most 16 KB of UTF-8, like the API: a character can be many bytes
 * (emoji with modifiers), and a message must fit the socket's frame limit.
 * Over it shows the same "too long" note.
 */
export const CHAT_MAX_BYTES = 16 * 1024;

const encoder = new TextEncoder();

/** The text to send, or why not: "empty" or "too-long". */
export function checkBody(text: string): { body: string; problem: "empty" | "too-long" | null } {
  const body = trimText(text);
  if (body === "") return { body, problem: "empty" };
  if (charCount(body) > CHAT_MAX_CHARS || encoder.encode(body).length > CHAT_MAX_BYTES) {
    return { body, problem: "too-long" };
  }
  return { body, problem: null };
}
