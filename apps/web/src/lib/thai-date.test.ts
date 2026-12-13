import { describe, expect, it } from "vitest";
import { formatThaiDate, formatThaiMonth, formatThaiTime } from "@/lib/thai-date";

describe("formatThaiDate", () => {
  it("formats the PRD example with short weekday, short month and Buddhist year", () => {
    expect(formatThaiDate(new Date("2026-11-25T08:00:00+07:00"))).toBe("พ. 25 พ.ย. 2569");
  });

  it("uses Bangkok time even when the instant is still the previous day in UTC", () => {
    expect(formatThaiDate(new Date("2026-11-25T17:30:00Z"))).toBe("พฤ. 26 พ.ย. 2569");
  });

  it("rolls the Buddhist year at the new year in Bangkok", () => {
    expect(formatThaiDate(new Date("2026-12-31T17:00:00Z"))).toBe("ศ. 1 ม.ค. 2570");
  });

  it("uses the Thai short name of every weekday", () => {
    const week = [
      "2026-11-29",
      "2026-11-30",
      "2026-12-01",
      "2026-12-02",
      "2026-12-03",
      "2026-12-04",
      "2026-12-05",
    ].map((d) => formatThaiDate(new Date(`${d}T12:00:00+07:00`)).split(" ")[0]);
    expect(week).toEqual(["อา.", "จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส."]);
  });
});

describe("formatThaiTime", () => {
  it("formats the PRD example as zero-padded 24-hour time with น.", () => {
    expect(formatThaiTime(new Date("2026-11-25T06:58:00+07:00"))).toBe("06:58 น.");
  });

  it("shows midnight in Bangkok as 00:00", () => {
    expect(formatThaiTime(new Date("2026-11-25T17:00:00Z"))).toBe("00:00 น.");
  });
});

describe("formatThaiMonth", () => {
  it("names the month in full with the Buddhist year (calendar heading)", () => {
    expect(formatThaiMonth("2026-11")).toBe("พฤศจิกายน 2569");
    expect(formatThaiMonth("2027-02")).toBe("กุมภาพันธ์ 2570");
  });
});
