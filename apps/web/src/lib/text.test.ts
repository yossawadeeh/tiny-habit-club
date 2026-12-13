import { describe, expect, it } from "vitest";
import { trimText } from "./text";

// Same cases as TrimText in apps/api/shared/utils/text_test.go ([C #39]).
describe("trimText", () => {
  it.each([
    ["  วิ่งเช้า 3 กม.  ", "วิ่งเช้า 3 กม."],
    ["\uFEFFวิ่งเช้า\uFEFF", "วิ่งเช้า"],
    ["\u00A0\u3000วิ่ง\u2028\t\n", "วิ่ง"],
    ["\u0085วิ่ง\u0085", "วิ่ง"],
    ["วิ่ง  เช้า", "วิ่ง  เช้า"],
    ["\u200Bวิ่ง", "\u200Bวิ่ง"],
    ["", ""],
  ])("trims %j to %j like the API", (input, want) => {
    expect(trimText(input)).toBe(want);
  });
});
