import { describe, expect, it } from "vitest";
import type { ChatMessage } from "../api/chat-api";
import { checkBody } from "./body";
import { chatTime } from "./chat-time";
import { presenceText } from "./presence";
import { typingText } from "./typing";
import { addMessage, allMessages, newestSeq } from "./messages";
import { countNewFromOthers, mayHaveOlderUnread, unreadBadge, unreadLabel } from "./unread";

const m = (seq: number): ChatMessage => ({
  seq,
  clientMsgId: `c${String(seq)}`,
  body: String(seq),
  sentAt: "2026-11-25T07:03:00+07:00",
  sender: { id: "u", displayName: "ต้น", avatarUrl: null, hasLeft: false },
});

describe("chatTime (PRD 7.3)", () => {
  it("is the time on the server's today and the date and time before it", () => {
    expect(chatTime("2026-11-25T07:03:00+07:00", "2026-11-25")).toBe("07:03 น.");
    expect(chatTime("2026-11-24T23:59:00+07:00", "2026-11-25")).toBe("อ. 24 พ.ย. 2569 23:59 น.");
    expect(chatTime("2026-11-25T07:03:00+07:00", undefined)).toBe("พ. 25 พ.ย. 2569 07:03 น.");
  });
});

describe("messages", () => {
  it("merges history and live by seq, once each, oldest first", () => {
    const history = {
      pages: [
        { items: [m(3), m(4)], nextBefore: "3" },
        { items: [m(1), m(2)], nextBefore: null },
      ],
      pageParams: [undefined, "3"],
    };
    expect(allMessages(history, [m(6), m(4), m(5)]).map((x) => x.seq)).toEqual([1, 2, 3, 4, 5, 6]);
    expect(newestSeq(history)).toBe(4);
    expect(newestSeq({ pages: [{ items: [], nextBefore: null }], pageParams: [undefined] })).toBe(
      0,
    );
    expect(addMessage([m(1), m(3)], m(2)).map((x) => x.seq)).toEqual([1, 2, 3]);
    const same = [m(1)];
    expect(addMessage(same, m(1))).toBe(same);
  });
});

describe("checkBody (US-10.1 AC2)", () => {
  it("trims and allows 1–1,000 characters, a Thai letter with its marks being one", () => {
    expect(checkBody("   ").problem).toBe("empty");
    expect(checkBody(" ก่ ")).toEqual({ body: "ก่", problem: null });
    expect(checkBody("ก่".repeat(1000)).problem).toBeNull();
    expect(checkBody("ก่".repeat(1001)).problem).toBe("too-long");
  });

  it("is also at most 16 KB of UTF-8, like the API, so it always fits the socket's frame", () => {
    const family = "👨‍👩‍👧‍👦"; // one character, 25 bytes
    expect(checkBody(family.repeat(1000)).problem).toBe("too-long");
    const atCap = family.repeat(655) + "123456789"; // 664 characters, 16,384 bytes
    expect(checkBody(atCap).problem).toBeNull();
    expect(checkBody(atCap + "1").problem).toBe("too-long");
  });
});

describe("typingText (US-10.1 AC10)", () => {
  it("names one typer, counts several, and says nothing for none", () => {
    expect(typingText([])).toBeNull();
    expect(typingText(["ต้น"])).toBe("ต้นกำลังพิมพ์…");
    expect(typingText([undefined])).toBe("มีคนกำลังพิมพ์…");
    expect(typingText(["ต้น", "แฟน"])).toBe("2 คนกำลังพิมพ์…");
    expect(typingText(["ต้น", undefined, "แฟน"])).toBe("3 คนกำลังพิมพ์…");
  });
});

describe("presenceText (US-11.1, Look D club.dc.html)", () => {
  it("is null when nobody is in the room", () => {
    expect(presenceText([])).toBeNull();
  });

  it("names up to 3 people", () => {
    expect(presenceText(["ต้น"])).toBe("ต้น อยู่ในห้อง");
    expect(presenceText(["แฟน", "ต้น", "มายด์"])).toBe("แฟน, ต้น, มายด์ อยู่ในห้อง");
  });

  it("names the first 3 and counts the rest", () => {
    expect(presenceText(["ก", "ข", "ค", "ง", "จ"])).toBe("ก, ข, ค และอีก 2 คน อยู่ในห้อง");
  });

  it("says คุณ for me, always first, and keeps it when counting the rest", () => {
    expect(presenceText([], true)).toBe("คุณอยู่ในห้อง");
    expect(presenceText(["ต้น", "แฟน"], true)).toBe("คุณ, ต้น, แฟน อยู่ในห้อง");
    expect(presenceText(["ก", "ข", "ค", "ง"], true)).toBe("คุณ, ก, ข และอีก 2 คน อยู่ในห้อง");
  });
});

describe("unread badge on the chat button (US-10.1 AC12, C #65)", () => {
  const from = (seq: number, sender: string): ChatMessage => ({
    ...m(seq),
    sender: { id: sender, displayName: sender, avatarUrl: null, hasLeft: false },
  });

  it("counts only messages from others after the last seq seen", () => {
    const list = [from(1, "u2"), from(2, "me"), from(3, "u2"), from(4, "u3"), from(5, "me")];
    expect(countNewFromOthers(list, 0, "me")).toBe(3);
    expect(countNewFromOthers(list, 2, "me")).toBe(2);
    expect(countNewFromOthers(list, 5, "me")).toBe(0);
    // Older pages loading above never count.
    expect(countNewFromOthers([from(1, "u2")], 3, "me")).toBe(0);
  });

  it("shows the exact count up to 99, then 99+ (C #65)", () => {
    expect(unreadBadge(0)).toBeNull();
    expect(unreadBadge(1)).toBe("1");
    expect(unreadBadge(10)).toBe("10");
    expect(unreadBadge(99)).toBe("99");
    expect(unreadBadge(100)).toBe("99+");
    expect(unreadBadge(250, true)).toBe("99+");
  });

  it("adds + to the known count when older unread may be beyond the loaded page", () => {
    expect(unreadBadge(50, true)).toBe("50+");
    expect(unreadBadge(0, true)).toBeNull();
  });

  it("names the count for screen readers", () => {
    expect(unreadLabel(0)).toBe("เปิดแชท");
    expect(unreadLabel(2)).toBe("เปิดแชท (มีข้อความใหม่ 2 ข้อความ)");
    expect(unreadLabel(50, true)).toBe("เปิดแชท (มีข้อความใหม่ 50 ข้อความขึ้นไป)");
    expect(unreadLabel(120)).toBe("เปิดแชท (มีข้อความใหม่ 99 ข้อความขึ้นไป)");
  });

  it("knows older unread may exist only when an older page is left and it starts past the marker", () => {
    const list = [from(45, "u2"), from(46, "u2")];
    expect(mayHaveOlderUnread(list, 40, true)).toBe(true);
    expect(mayHaveOlderUnread(list, 44, true)).toBe(false); // 45 follows the marker
    expect(mayHaveOlderUnread(list, 40, false)).toBe(false); // nothing older
    expect(mayHaveOlderUnread([], 40, true)).toBe(false);
  });
});
