import { z } from "zod";

/** Count user-perceived characters (Thai marks / emoji = 1), same as the API. */
export function charCount(s: string): number {
  return Array.from(new Intl.Segmenter("th", { granularity: "grapheme" }).segment(s)).length;
}

/** Password length is counted in code points on the API (8–72, US-1.1 AC3). */
function codePointCount(s: string): number {
  return Array.from(s).length;
}

const email = z.string().trim().min(1, "กรุณากรอก Email").pipe(z.email("รูปแบบ Email ไม่ถูกต้อง"));

export const password = z
  .string()
  .refine((v) => codePointCount(v) >= 8 && codePointCount(v) <= 72, "Password ต้องยาว 8–72 ตัวอักษร");

export const displayNameSchema = z
  .string()
  .trim()
  .refine((v) => charCount(v) >= 1 && charCount(v) <= 30, "ชื่อที่แสดงต้องยาว 1–30 ตัวอักษร");

export const loginSchema = z.object({
  email,
  password: z.string().min(1, "กรุณากรอก Password"),
});
export type LoginForm = z.infer<typeof loginSchema>;

export const registerSchema = z
  .object({
    displayName: displayNameSchema,
    email,
    password,
    passwordConfirm: z.string(),
  })
  .refine((v) => v.password === v.passwordConfirm, {
    path: ["passwordConfirm"],
    error: "Password ทั้งสองช่องไม่ตรงกัน",
  });
export type RegisterForm = z.infer<typeof registerSchema>;

export const changePasswordSchema = z
  .object({
    currentPassword: z.string().min(1, "กรุณากรอกรหัสผ่านปัจจุบัน"),
    newPassword: password,
    newPasswordConfirm: z.string(),
  })
  .refine((v) => v.newPassword === v.newPasswordConfirm, {
    path: ["newPasswordConfirm"],
    error: "Password ทั้งสองช่องไม่ตรงกัน",
  });
export type ChangePasswordForm = z.infer<typeof changePasswordSchema>;
