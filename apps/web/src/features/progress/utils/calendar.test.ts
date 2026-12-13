import { describe, expect, it } from "vitest";
import { addDays, addMonths, dayOfMonth, weekdayOf } from "./calendar";

describe("calendar arithmetic", () => {
  it("moves across month and year ends", () => {
    expect(addDays("2026-12-01", -1)).toBe("2026-11-30");
    expect(addDays("2027-02-28", 1)).toBe("2027-03-01");
    expect(addMonths("2026-01", -1)).toBe("2025-12");
    expect(addMonths("2026-12", 1)).toBe("2027-01");
  });

  it("knows the weekday of a date whatever the device timezone", () => {
    expect(weekdayOf("2026-11-01")).toBe(0);
    expect(weekdayOf("2026-11-25")).toBe(3);
    expect(weekdayOf("2027-02-01")).toBe(1);
    expect(dayOfMonth("2026-11-05")).toBe(5);
  });
});
