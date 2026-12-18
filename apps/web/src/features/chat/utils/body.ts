import { charCount, trimText } from "@/lib/text";

/** A message is 1–1,000 characters after trimming, counted like the API (US-10.1 AC2). */
export const CHAT_MAX_CHARS = 1000;

/** The text to send, or why not: "empty" or "too-long". */
export function checkBody(text: string): { body: string; problem: "empty" | "too-long" | null } {
  const body = trimText(text);
  if (body === "") return { body, problem: "empty" };
  if (charCount(body) > CHAT_MAX_CHARS) return { body, problem: "too-long" };
  return { body, problem: null };
}
