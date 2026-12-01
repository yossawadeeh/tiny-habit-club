import { describe, expect, it } from "vitest";
import { isUnauthorizedError, makeApiError, safeNextPath, toApiError } from "@/service/api-error";

describe("toApiError", () => {
  it("reads the code and Thai message from the API envelope", () => {
    const err = makeApiError(409, "EMAIL_TAKEN", "Email นี้ถูกใช้แล้ว");
    expect(toApiError(err)).toEqual({
      status: 409,
      code: "EMAIL_TAKEN",
      message: "Email นี้ถูกใช้แล้ว",
    });
  });

  it("recognizes a 401 as not signed in", () => {
    expect(isUnauthorizedError(makeApiError(401, "UNAUTHENTICATED", "x"))).toBe(true);
    expect(isUnauthorizedError(makeApiError(403, "FORBIDDEN", "x"))).toBe(false);
  });

  it("falls back to a generic message for anything else", () => {
    expect(toApiError(new Error("boom")).message).toBe("เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง");
  });
});

describe("safeNextPath", () => {
  it("keeps in-app paths", () => {
    expect(safeNextPath("/clubs/abc?tab=chat")).toBe("/clubs/abc?tab=chat");
  });

  it("rejects missing, external and protocol-relative targets", () => {
    for (const bad of [null, undefined, "", "https://evil.test", "//evil.test", "/\\evil.test"]) {
      expect(safeNextPath(bad)).toBe("/home");
    }
  });
});
