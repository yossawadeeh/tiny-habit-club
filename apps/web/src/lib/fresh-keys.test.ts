import { describe, expect, it } from "vitest";
import { freshKeys } from "./fresh-keys";

describe("freshKeys", () => {
  it("finds keys that were not there before", () => {
    expect([...freshKeys(new Set(["a", "b"]), ["a", "b", "c"], false)]).toEqual(["c"]);
  });

  it("finds nothing when the keys are the same or fewer", () => {
    expect(freshKeys(new Set(["a", "b"]), ["b", "a"], false).size).toBe(0);
    expect(freshKeys(new Set(["a", "b"]), ["a"], false).size).toBe(0);
  });

  it("in leading mode counts only keys above the first known one (new on top, not older pages)", () => {
    // 3 is new on top; 1 was appended below (an older page).
    expect([...freshKeys(new Set(["2"]), ["3", "2", "1"], true)]).toEqual(["3"]);
  });

  it("in leading mode finds nothing when the first key is already known", () => {
    expect(freshKeys(new Set(["2"]), ["2", "1"], true).size).toBe(0);
  });
});
