import { describe, expect, it } from "vitest";
import { discountCodeSchema } from "./discount";

describe("discountCodeSchema", () => {
  it("accepts a valid code and normalizes it to trimmed uppercase", () => {
    const result = discountCodeSchema.safeParse({ code: "  summer24  " });
    expect(result.success).toBe(true);
    expect(result.success && result.data.code).toBe("SUMMER24");
  });

  it("accepts codes at the length boundaries (4 and 12 characters)", () => {
    expect(discountCodeSchema.safeParse({ code: "SAVE" }).success).toBe(true);
    expect(discountCodeSchema.safeParse({ code: "ABCDEFGH1234" }).success).toBe(true);
  });

  it("rejects an empty code with the required message", () => {
    const result = discountCodeSchema.safeParse({ code: "   " });
    expect(result.success).toBe(false);
    expect(!result.success && result.error.issues[0]?.message).toBe("กรุณากรอกรหัสส่วนลด");
  });

  it("rejects codes outside the 4-12 length range", () => {
    expect(discountCodeSchema.safeParse({ code: "ABC" }).success).toBe(false);
    expect(discountCodeSchema.safeParse({ code: "ABCDEFGH12345" }).success).toBe(false);
  });

  it("rejects codes with characters other than A-Z and 0-9", () => {
    const result = discountCodeSchema.safeParse({ code: "SAVE-10" });
    expect(result.success).toBe(false);
    expect(!result.success && result.error.issues[0]?.message).toBe(
      "รหัสส่วนลดต้องเป็นตัวอักษร A-Z หรือตัวเลข ยาว 4-12 ตัว",
    );
  });

  it("rejects a missing code field", () => {
    expect(discountCodeSchema.safeParse({}).success).toBe(false);
  });
});
