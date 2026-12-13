import { useCallback, useEffect, useRef, useState } from "react";
import { toApiError } from "@/service/api-error";
import { uploadCheckInPhoto } from "../api/checkins-api";

/** Same limit as the server (US-6.1 AC1.2): checked here to save an upload. */
export const MAX_PHOTO_BYTES = 5 * 1024 * 1024;

export type PhotoAttachment =
  | { status: "none" }
  | { status: "uploading"; file: File; preview: string }
  | { status: "ready"; file: File; preview: string; fileId: string }
  | {
      status: "failed";
      file: File;
      preview: string | null;
      message: string;
      /** Network or server trouble: the same file may work on a retry. */
      retryable: boolean;
    };

/**
 * The photo of the check-in sheet (ADR 0004): uploaded as soon as it is
 * picked, so a failure shows before anything is saved (AC1.5). Only the
 * latest pick counts; a slow answer for a removed photo is ignored.
 */
export function usePhotoAttachment() {
  const [photo, setPhoto] = useState<PhotoAttachment>({ status: "none" });
  const attempt = useRef(0);
  const previewRef = useRef<string | null>(null);

  const setPreview = useCallback((next: string | null) => {
    if (previewRef.current && previewRef.current !== next) {
      URL.revokeObjectURL(previewRef.current);
    }
    previewRef.current = next;
  }, []);

  useEffect(
    () => () => {
      attempt.current += 1;
      setPreview(null);
    },
    [setPreview],
  );

  const upload = useCallback((file: File, preview: string) => {
    attempt.current += 1;
    const mine = attempt.current;
    setPhoto({ status: "uploading", file, preview });
    uploadCheckInPhoto(file).then(
      ({ id }) => {
        if (attempt.current === mine) setPhoto({ status: "ready", file, preview, fileId: id });
      },
      (err: unknown) => {
        if (attempt.current !== mine) return;
        const e = toApiError(err);
        setPhoto({
          status: "failed",
          file,
          preview,
          message: e.message,
          retryable: e.status === null || e.status >= 500,
        });
      },
    );
  }, []);

  const pick = useCallback(
    (file: File) => {
      if (file.size > MAX_PHOTO_BYTES) {
        attempt.current += 1;
        setPreview(null);
        setPhoto({
          status: "failed",
          file,
          preview: null,
          message: "ไฟล์ต้องมีขนาดไม่เกิน 5 MB",
          retryable: false,
        });
        return;
      }
      const preview = URL.createObjectURL(file);
      setPreview(preview);
      upload(file, preview);
    },
    [setPreview, upload],
  );

  const retry = useCallback(() => {
    if (photo.status === "failed" && photo.retryable && photo.preview) {
      upload(photo.file, photo.preview);
    }
  }, [photo, upload]);

  const remove = useCallback(() => {
    attempt.current += 1;
    setPreview(null);
    setPhoto({ status: "none" });
  }, [setPreview]);

  return { photo, pick, retry, remove };
}
