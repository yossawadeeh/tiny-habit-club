import { randomBytes } from "node:crypto";
import { deflateSync } from "node:zlib";

const MB = 1024 * 1024;

const CRC_TABLE = Array.from({ length: 256 }, (_, n) => {
  let c = n;
  for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
  return c >>> 0;
});

function crc32(buf: Buffer): number {
  let c = 0xffffffff;
  for (const byte of buf) c = (CRC_TABLE[(c ^ byte) & 0xff] ?? 0) ^ (c >>> 8);
  return (c ^ 0xffffffff) >>> 0;
}

function chunk(type: string, data: Buffer): Buffer {
  const head = Buffer.alloc(4);
  head.writeUInt32BE(data.length);
  const body = Buffer.concat([Buffer.from(type, "ascii"), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(body));
  return Buffer.concat([head, body, crc]);
}

/**
 * A real RGB PNG of random noise, so it can't compress: its size on disk is
 * about `side * side * 3` bytes. Valid for the server (decodes, and is well
 * under the pixel cap), unlike padding a small image with zeros.
 */
export function noisyPng(side: number): Buffer {
  const rowLength = 1 + side * 3; // a filter byte (0 = none), then RGB
  const raw = randomBytes(rowLength * side);
  for (let y = 0; y < side; y++) raw[y * rowLength] = 0;
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(side, 0);
  ihdr.writeUInt32BE(side, 4);
  ihdr[8] = 8; // bit depth
  ihdr[9] = 2; // colour type: RGB
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw, { level: 0 })),
    chunk("IEND", Buffer.alloc(0)),
  ]);
}

/** ~8.7 MB: over the old 2 MB and 5 MB limits, under 10 MB. */
export function pngBetween5And10MB(): Buffer {
  const png = noisyPng(1700);
  if (png.length < 8 * MB || png.length > 10 * MB)
    throw new Error(`png is ${String(png.length)} bytes`);
  return png;
}

/** ~10.8 MB: over the 10 MB limit. */
export function pngOver10MB(): Buffer {
  const png = noisyPng(1900);
  if (png.length <= 10 * MB) throw new Error(`png is only ${String(png.length)} bytes`);
  return png;
}

/**
 * A valid PNG of exactly 10 MB + 1 byte (noise plus bytes after IEND, which
 * decoders ignore). Small enough to fit the server's body limit, so the
 * server reads it all and answers with the Thai "too large" message; a much
 * bigger body is cut off by the body limit and the connection may reset
 * before a proxy has finished sending (a 502 in the dev proxy).
 */
export function pngJustOver10MB(): Buffer {
  const png = noisyPng(1700);
  return Buffer.concat([png, Buffer.alloc(10 * MB + 1 - png.length)]);
}
