import { describe, expect, it } from "vitest";
import { clubInfoSchema, clubSchema } from "./club-schema";
import { CLUB_EMOJIS } from "./club-emojis";
import { clampTarget, goalLabel } from "./goal";

const valid = {
  emoji: "🏃",
  name: "วิ่งเช้า 3 กม.",
  description: "",
  goalType: "weekly",
  goalTarget: 3,
} as const;

function firstError(input: Record<string, unknown>): string | undefined {
  const r = clubSchema.safeParse(input);
  return r.success ? undefined : r.error.issues[0]?.message;
}

describe("goalLabel", () => {
  it("matches the PRD wording for every goal type", () => {
    expect(goalLabel({ type: "daily", target: 1 })).toBe("ทุกวัน");
    expect(goalLabel({ type: "weekly", target: 3 })).toBe("อย่างน้อย 3 ครั้ง/สัปดาห์");
    expect(goalLabel({ type: "monthly", target: 8 })).toBe("อย่างน้อย 8 ครั้ง/เดือน");
  });
});

describe("clampTarget", () => {
  it("keeps targets inside 1–7 per week, 1–28 per month and exactly 1 per day", () => {
    expect(clampTarget("weekly", 0)).toBe(1);
    expect(clampTarget("weekly", 8)).toBe(7);
    expect(clampTarget("monthly", 29)).toBe(28);
    expect(clampTarget("daily", 5)).toBe(1);
  });
});

describe("clubSchema", () => {
  it("accepts a valid club and the name/description boundaries", () => {
    expect(firstError(valid)).toBeUndefined();
    expect(firstError({ ...valid, name: "ก" })).toBeUndefined();
    expect(firstError({ ...valid, name: "ก".repeat(50) })).toBeUndefined();
    expect(firstError({ ...valid, description: "ก".repeat(300) })).toBeUndefined();
  });

  it("rejects names outside 1–50 and descriptions over 300 characters", () => {
    expect(firstError({ ...valid, name: "   " })).toBe("ชื่อ Club ต้องยาว 1–50 ตัวอักษร");
    expect(firstError({ ...valid, name: "ก".repeat(51) })).toBe("ชื่อ Club ต้องยาว 1–50 ตัวอักษร");
    expect(firstError({ ...valid, description: "ก".repeat(301) })).toBe(
      "คำอธิบายต้องยาวไม่เกิน 300 ตัวอักษร",
    );
  });

  it("trims names and descriptions like the API (TrimText), U+0085 included", () => {
    expect(firstError({ ...valid, name: "\u0085" })).toBe("ชื่อ Club ต้องยาว 1–50 ตัวอักษร");
    expect(clubInfoSchema.safeParse({ emoji: "🏃", name: "\u0085", description: "" }).success).toBe(
      false,
    );
    const r = clubSchema.parse({
      ...valid,
      name: "\uFEFFวิ่ง\u0085",
      description: "\u0085อ่าน\u00A0",
    });
    expect([r.name, r.description]).toEqual(["วิ่ง", "อ่าน"]);
  });

  it("rejects targets outside the range of the goal type", () => {
    expect(firstError({ ...valid, goalTarget: 8 })).toMatch(/1–7/);
    expect(firstError({ ...valid, goalType: "monthly", goalTarget: 29 })).toMatch(/1–28/);
    expect(firstError({ ...valid, goalType: "monthly", goalTarget: 28 })).toBeUndefined();
  });

  it("only allows the 20 emoji from the set", () => {
    expect(CLUB_EMOJIS).toHaveLength(20);
    expect(clubSchema.safeParse({ ...valid, emoji: "🦄" }).success).toBe(false);
  });
});
