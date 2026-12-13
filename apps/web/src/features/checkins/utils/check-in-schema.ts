import { z } from "zod";
import { charCount } from "@/lib/text";

export const CHECK_IN_MESSAGE_MAX = 500;

/** Optional short message, ≤ 500 characters counted like the API (US-6.1 AC1.1). */
export const checkInMessageSchema = z.object({
  message: z
    .string()
    .trim()
    .refine(
      (v) => charCount(v) <= CHECK_IN_MESSAGE_MAX,
      `ข้อความต้องยาวไม่เกิน ${String(CHECK_IN_MESSAGE_MAX)} ตัวอักษร`,
    ),
});
export type CheckInMessageForm = z.infer<typeof checkInMessageSchema>;
