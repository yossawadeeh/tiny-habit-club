import { useState } from "react";
import { cn } from "@/lib/utils";
import { checkInPhotoUrl } from "@/lib/check-in-photo";

export interface CheckInPhotoImageProps {
  clubId: string;
  checkInId: string;
  alt: string;
  className?: string;
  /** Shown instead of the photo when it can't be loaded (removed, or the link expired). */
  fallback: string;
}

/** A check-in photo from the members-only route, with a fallback instead of a broken image. */
export function CheckInPhotoImage({
  clubId,
  checkInId,
  alt,
  className,
  fallback,
}: CheckInPhotoImageProps) {
  const [failed, setFailed] = useState(false);
  if (failed) {
    return (
      <span
        role="img"
        // Say why there's no photo, not only what it was meant to be.
        aria-label={alt ? `${alt} (โหลดรูปไม่ได้)` : alt}
        className={cn(
          "flex items-center justify-center bg-subtle p-2 text-center text-sm text-muted-strong",
          className,
        )}
      >
        {fallback}
      </span>
    );
  }
  return (
    <img
      src={checkInPhotoUrl(clubId, checkInId)}
      alt={alt}
      className={className}
      onError={() => {
        setFailed(true);
      }}
    />
  );
}
