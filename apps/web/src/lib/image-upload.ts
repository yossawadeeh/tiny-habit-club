/**
 * The one size limit of every image upload (profile picture, F2 AC5, and
 * check-in photo, US-6.1 AC1.2), 10 MB since [C #71]. The server enforces the
 * same limit (`utils.MaxImageBytes`); checking here only saves an upload.
 */
export const IMAGE_MAX_MB = 10;
export const IMAGE_MAX_BYTES = IMAGE_MAX_MB * 1024 * 1024;
export const IMAGE_TOO_LARGE_MESSAGE = `ไฟล์ต้องมีขนาดไม่เกิน ${String(IMAGE_MAX_MB)} MB`;

/**
 * How long one upload may take: a full 10 MB file on a slow phone connection
 * (the default 10 s request timeout would cut it off).
 */
export const IMAGE_UPLOAD_TIMEOUT_MS = 90_000;

export function isImageTooLarge(file: Pick<File, "size">): boolean {
  return file.size > IMAGE_MAX_BYTES;
}
