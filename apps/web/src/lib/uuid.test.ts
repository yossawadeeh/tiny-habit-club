import { afterEach, describe, expect, it, vi } from "vitest";
import { randomId } from "./uuid";

const V4 = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const realCrypto = globalThis.crypto;

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("randomId", () => {
  it("uses crypto.randomUUID when there is one", () => {
    expect(randomId()).toMatch(V4);
  });

  it("builds a v4 UUID from getRandomValues on plain http, where randomUUID is missing", () => {
    vi.stubGlobal("crypto", {
      getRandomValues: (a: Uint8Array<ArrayBuffer>) => realCrypto.getRandomValues(a),
    });
    expect(typeof crypto.randomUUID).toBe("undefined");
    const ids = new Set(Array.from({ length: 50 }, () => randomId()));
    expect(ids.size).toBe(50);
    for (const id of ids) expect(id).toMatch(V4);
  });
});
