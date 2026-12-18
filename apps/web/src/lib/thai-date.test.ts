import { describe, expect, it } from "vitest";
import {
  appDayOf,
  formatLastSeenThai,
  formatRelativeThai,
  formatThaiDate,
  formatThaiMonth,
  formatThaiTime,
} from "@/lib/thai-date";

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

describe("formatRelativeThai (PRD 7.3: Activity and Chat)", () => {
  const now = new Date("2026-11-25T10:00:00+07:00");
  const ago = (ms: number) => new Date(now.getTime() - ms);

  it("says เมื่อสักครู่ under a minute, and for a time a little ahead of this device's clock", () => {
    expect(formatRelativeThai(ago(0), now)).toBe("เมื่อสักครู่");
    expect(formatRelativeThai(ago(59_999), now)).toBe("เมื่อสักครู่");
    expect(formatRelativeThai(ago(-30_000), now)).toBe("เมื่อสักครู่");
  });

  it("counts whole minutes under an hour", () => {
    expect(formatRelativeThai(ago(60_000), now)).toBe("1 นาทีที่แล้ว");
    expect(formatRelativeThai(ago(5 * 60_000 + 59_000), now)).toBe("5 นาทีที่แล้ว");
    expect(formatRelativeThai(ago(59 * 60_000), now)).toBe("59 นาทีที่แล้ว");
  });

  it("counts whole hours under 24 hours", () => {
    expect(formatRelativeThai(ago(60 * 60_000), now)).toBe("1 ชั่วโมงที่แล้ว");
    expect(formatRelativeThai(ago(23 * 3_600_000 + 59 * 60_000), now)).toBe("23 ชั่วโมงที่แล้ว");
  });

  it("goes back to the date format from 24 hours on", () => {
    expect(formatRelativeThai(ago(24 * 3_600_000), now)).toBe("อ. 24 พ.ย. 2569");
    expect(formatRelativeThai(new Date("2026-11-01T08:00:00+07:00"), now)).toBe("อา. 1 พ.ย. 2569");
  });
});

describe("appDayOf", () => {
  it("is the Bangkok calendar day, not the device's", () => {
    expect(appDayOf(new Date("2026-11-24T17:30:00Z"))).toBe("2026-11-25");
    expect(appDayOf(new Date("2026-11-24T16:59:00Z"))).toBe("2026-11-24");
  });
});

describe("formatLastSeenThai (US-11.1 AC5: ออนไลน์ล่าสุด …)", () => {
  const now = new Date("2026-11-25T20:00:00+07:00");
  const ago = (ms: number) => new Date(now.getTime() - ms);
  const MIN = 60_000;
  const HOUR = 60 * MIN;
  const DAY = 24 * HOUR;

  it("reads เมื่อสักครู่ under a minute, and for a time slightly ahead (clock skew)", () => {
    expect(formatLastSeenThai(ago(59_000), now)).toBe("เมื่อสักครู่");
    expect(formatLastSeenThai(ago(-5_000), now)).toBe("เมื่อสักครู่");
  });

  it("counts whole minutes, then hours", () => {
    expect(formatLastSeenThai(ago(MIN), now)).toBe("1 นาทีที่แล้ว");
    expect(formatLastSeenThai(ago(15 * MIN + 30_000), now)).toBe("15 นาทีที่แล้ว");
    expect(formatLastSeenThai(ago(HOUR - 1), now)).toBe("59 นาทีที่แล้ว");
    expect(formatLastSeenThai(ago(HOUR), now)).toBe("1 ชั่วโมงที่แล้ว");
    expect(formatLastSeenThai(ago(2 * HOUR + 59 * MIN), now)).toBe("2 ชั่วโมงที่แล้ว");
  });

  it("counts days up to 7, unlike Activity which turns to a date after 24 hours", () => {
    expect(formatLastSeenThai(ago(DAY - 1), now)).toBe("23 ชั่วโมงที่แล้ว");
    expect(formatLastSeenThai(ago(DAY), now)).toBe("1 วันที่แล้ว");
    expect(formatLastSeenThai(ago(7 * DAY), now)).toBe("7 วันที่แล้ว");
  });

  it("shows the date (PRD 7.3) from more than 7 days, in Bangkok time", () => {
    expect(formatLastSeenThai(ago(7 * DAY + 1), now)).toBe("พ. 18 พ.ย. 2569");
    // 17 Nov 20:30 UTC is already 18 Nov 03:30 in Bangkok.
    expect(formatLastSeenThai(new Date("2026-11-17T20:30:00Z"), now)).toBe("พ. 18 พ.ย. 2569");
  });
});
