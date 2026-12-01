import { describe, expect, it } from "vitest";
import { registerSchema } from "./auth-schemas";

const valid = {
  displayName: "มายด์",
  email: "mind@x.com",
  password: "password1",
  passwordConfirm: "password1",
};

function firstError(input: Record<string, string>): string | undefined {
  const r = registerSchema.safeParse(input);
  return r.success ? undefined : r.error.issues[0]?.message;
}

describe("registerSchema", () => {
  it("accepts a valid sign-up", () => {
    expect(registerSchema.safeParse(valid).success).toBe(true);
  });

  it("enforces password length 8–72 characters, counting Thai letters as one", () => {
    const pw = (n: number) => "ก".repeat(n);
    expect(firstError({ ...valid, password: pw(7), passwordConfirm: pw(7) })).toBe(
      "Password ต้องยาว 8–72 ตัวอักษร",
    );
    expect(firstError({ ...valid, password: pw(8), passwordConfirm: pw(8) })).toBeUndefined();
    expect(firstError({ ...valid, password: pw(72), passwordConfirm: pw(72) })).toBeUndefined();
    expect(firstError({ ...valid, password: pw(73), passwordConfirm: pw(73) })).toBe(
      "Password ต้องยาว 8–72 ตัวอักษร",
    );
  });

  it("requires the confirmation to match", () => {
    expect(firstError({ ...valid, passwordConfirm: "password2" })).toBe("Password ทั้งสองช่องไม่ตรงกัน");
  });

  it("rejects an invalid email", () => {
    expect(firstError({ ...valid, email: "mind@" })).toBe("รูปแบบ Email ไม่ถูกต้อง");
  });

  it("allows a display name of 30 emoji but not 31, and not only spaces", () => {
    expect(firstError({ ...valid, displayName: "🏃‍♀️".repeat(30) })).toBeUndefined();
    expect(firstError({ ...valid, displayName: "🏃‍♀️".repeat(31) })).toBe(
      "ชื่อที่แสดงต้องยาว 1–30 ตัวอักษร",
    );
    expect(firstError({ ...valid, displayName: "   " })).toBe("ชื่อที่แสดงต้องยาว 1–30 ตัวอักษร");
  });
});
