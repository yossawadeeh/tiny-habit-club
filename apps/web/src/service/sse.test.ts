import { describe, expect, it } from "vitest";
import { createSseParser } from "./sse";

describe("SSE parser", () => {
  it("reads id, event and data of each message", () => {
    const parse = createSseParser();
    expect(parse('id: 3\nevent: checkin.created\ndata: {"a":1}\n\n')).toEqual([
      { id: "3", event: "checkin.created", data: '{"a":1}' },
    ]);
  });

  it("joins a message split across chunks, including CRLF line ends", () => {
    const parse = createSseParser();
    expect(parse("id: 4\r\nevent: rea")).toEqual([]);
    expect(parse("dy\r\ndata: {}\r")).toEqual([]);
    expect(parse("\n\r\nid: 5\nevent: reset\ndata: {}\n\n")).toEqual([
      { id: "4", event: "ready", data: "{}" },
      { id: "5", event: "reset", data: "{}" },
    ]);
  });

  it("ignores heartbeat comments and joins multi-line data", () => {
    const parse = createSseParser();
    expect(parse(": heartbeat\n\nevent: x\ndata: a\ndata: b\n\n")).toEqual([
      { id: null, event: "x", data: "a\nb" },
    ]);
  });
});
