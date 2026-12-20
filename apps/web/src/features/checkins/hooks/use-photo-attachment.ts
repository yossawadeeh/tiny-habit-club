import { useCallback, useEffect, useRef, useState } from "react";
import { IMAGE_TOO_LARGE_MESSAGE, isImageTooLarge } from "@/lib/image-upload";
import { toApiError } from "@/service/api-error";
import { uploadCheckInPhoto } from "../api/checkins-api";

export type PhotoAttachment =
  | { status: "none" }
  | { status: "uploading"; file: File; preview: string }
  | { status: "ready"; file: File; preview: string; fileId: string }
  | {
      status: "failed";
      file: File;
      preview: string | null;
      message: string;
      /**
       * What can still help: "retry" the same file (network or server
       * trouble), "pick" another file (this one was refused), or "none"
       * (daily limit reached: only checking in without a photo is left).
       */
      next: "retry" | "pick" | "none";
    };

function nextStep(status: number | null): "retry" | "pick" | "none" {
  if (status === null || status >= 500) return "retry";
  return status === 429 ? "none" : "pick";
}

/**
 * The photo of the check-in sheet (ADR 0004): uploaded as soon as it is
 * picked, so a failure shows before anything is saved (AC1.5). Only the
 * latest pick counts: removing the photo or closing the sheet aborts the
 * request, and a late answer for an old pick is ignored.
 */
export function usePhotoAttachment() {
  const [photo, setPhoto] = useState<PhotoAttachment>({ status: "none" });
  const attempt = useRef(0);
  const inFlight = useRef<AbortController | null>(null);
  const previewRef = useRef<string | null>(null);

  /** Starts a new attempt: aborts the previous request, if any. */
  const nextAttempt = useCallback(() => {
    inFlight.current?.abort();
    inFlight.current = null;
    attempt.current += 1;
    return attempt.current;
  }, []);

  const setPreview = useCallback((next: string | null) => {
    if (previewRef.current && previewRef.current !== next) {
      URL.revokeObjectURL(previewRef.current);
    }
    previewRef.current = next;
  }, []);

  useEffect(
    () => () => {
      nextAttempt();
      setPreview(null);
    },
    [nextAttempt, setPreview],
  );

  const upload = useCallback(
    (file: File, preview: string) => {
      const mine = nextAttempt();
      const controller = new AbortController();
      inFlight.current = controller;
      setPhoto({ status: "uploading", file, preview });
      uploadCheckInPhoto(file, controller.signal).then(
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
            next: nextStep(e.status),
          });
        },
      );
    },
    [nextAttempt],
  );

  const pick = useCallback(
    (file: File) => {
      // Same limit as the server (US-6.1 AC1.2): checked here to save an upload.
      if (isImageTooLarge(file)) {
        nextAttempt();
        setPreview(null);
        setPhoto({
          status: "failed",
          file,
          preview: null,
          message: IMAGE_TOO_LARGE_MESSAGE,
          next: "pick",
        });
        return;
      }
      const preview = URL.createObjectURL(file);
      setPreview(preview);
      upload(file, preview);
    },
    [nextAttempt, setPreview, upload],
  );

  const retry = useCallback(() => {
    if (photo.status === "failed" && photo.next === "retry" && photo.preview) {
      upload(photo.file, photo.preview);
    }
  }, [photo, upload]);

  const remove = useCallback(() => {
    nextAttempt();
    setPreview(null);
    setPhoto({ status: "none" });
  }, [nextAttempt, setPreview]);

  return { photo, pick, retry, remove };
}
