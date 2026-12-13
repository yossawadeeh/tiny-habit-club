import { z } from "zod";
import { charCount, trimText } from "@/lib/text";
import { CLUB_EMOJIS } from "./club-emojis";
import { GOAL_RANGE } from "./goal";

// overwrite(trimText) rather than trim(): trims exactly what the API trims (TrimText).
const emojis = CLUB_EMOJIS.map((e) => e.emoji) as [string, ...string[]];

export const clubSchema = z
  .object({
    emoji: z.enum(emojis),
    name: z
      .string()
      .overwrite(trimText)
      .refine((v) => charCount(v) >= 1 && charCount(v) <= 50, "ชื่อ Club ต้องยาว 1–50 ตัวอักษร"),
    description: z
      .string()
      .overwrite(trimText)
      .refine((v) => charCount(v) <= 300, "คำอธิบายต้องยาวไม่เกิน 300 ตัวอักษร"),
    goalType: z.enum(["daily", "weekly", "monthly"]),
    goalTarget: z.number().int(),
  })
  .refine(
    (v) => v.goalTarget >= GOAL_RANGE[v.goalType].min && v.goalTarget <= GOAL_RANGE[v.goalType].max,
    { path: ["goalTarget"], error: "เป้าหมาย: ต่อสัปดาห์ 1–7 ครั้ง หรือต่อเดือน 1–28 ครั้ง" },
  );
export type ClubForm = z.infer<typeof clubSchema>;

export const clubInfoSchema = z.object({
  emoji: z.enum(emojis),
  name: z
    .string()
    .overwrite(trimText)
    .refine((v) => charCount(v) >= 1 && charCount(v) <= 50, "ชื่อ Club ต้องยาว 1–50 ตัวอักษร"),
  description: z
    .string()
    .overwrite(trimText)
    .refine((v) => charCount(v) <= 300, "คำอธิบายต้องยาวไม่เกิน 300 ตัวอักษร"),
});
export type ClubInfoForm = z.infer<typeof clubInfoSchema>;
