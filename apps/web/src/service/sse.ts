/** One server-sent event (text/event-stream). id is null when the message had none. */
export interface SseMessage {
  id: string | null;
  event: string;
  data: string;
}

/**
 * Returns a parser that takes the stream's text chunk by chunk and returns
 * the messages completed so far. Comment lines (heartbeats) are skipped.
 */
export function createSseParser(): (chunk: string) => SseMessage[] {
  let buffer = "";
  let id: string | null = null;
  let event = "";
  let data: string[] = [];
  return (chunk) => {
    buffer += chunk;
    const out: SseMessage[] = [];
    // A trailing "\r" may be the first half of "\r\n": wait for the next chunk.
    const re = /\r\n|\r(?!$)|\n/g;
    let start = 0;
    for (let m = re.exec(buffer); m; m = re.exec(buffer)) {
      const line = buffer.slice(start, m.index);
      start = m.index + m[0].length;
      if (line === "") {
        if (data.length > 0 || event !== "") {
          out.push({ id, event: event || "message", data: data.join("\n") });
        }
        id = null;
        event = "";
        data = [];
        continue;
      }
      if (line.startsWith(":")) continue;
      const colon = line.indexOf(":");
      const field = colon === -1 ? line : line.slice(0, colon);
      let value = colon === -1 ? "" : line.slice(colon + 1);
      if (value.startsWith(" ")) value = value.slice(1);
      if (field === "id") id = value;
      else if (field === "event") event = value;
      else if (field === "data") data.push(value);
    }
    buffer = buffer.slice(start);
    return out;
  };
}
