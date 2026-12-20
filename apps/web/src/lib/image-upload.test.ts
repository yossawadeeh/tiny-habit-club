import { describe, expect, it } from "vitest";
import {
  IMAGE_MAX_BYTES,
  IMAGE_MAX_MB,
  IMAGE_TOO_LARGE_MESSAGE,
  IMAGE_UPLOAD_TIMEOUT_MS,
  isImageTooLarge,
} from "./image-upload";

// One limit for every image upload ([C #71]): profile picture and check-in photo.
describe("image upload limit", () => {
  it("is 10 MB, and the Thai message says so", () => {
    expect(IMAGE_MAX_MB).toBe(10);
    expect(IMAGE_MAX_BYTES).toBe(10 * 1024 * 1024);
    expect(IMAGE_TOO_LARGE_MESSAGE).toBe("ไฟล์ต้องมีขนาดไม่เกิน 10 MB");
  });

  it("accepts exactly 10 MB and refuses one byte more", () => {
    expect(isImageTooLarge({ size: 10 * 1024 * 1024 })).toBe(false);
    expect(isImageTooLarge({ size: 10 * 1024 * 1024 + 1 })).toBe(true);
  });

  it("gives a slow phone time to send 10 MB", () => {
    // 10 MB in the time allowed is at least ~1 Mbps.
    expect((IMAGE_MAX_BYTES * 8) / (IMAGE_UPLOAD_TIMEOUT_MS / 1000)).toBeLessThan(1_000_000);
  });
});
