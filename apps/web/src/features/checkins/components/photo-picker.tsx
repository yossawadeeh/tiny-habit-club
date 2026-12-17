import { useId, useRef } from "react";
import { Button } from "@/components/button";
import type { PhotoAttachment } from "../hooks/use-photo-attachment";

export interface PhotoPickerProps {
  photo: PhotoAttachment;
  onPick: (file: File) => void;
  onRetry: () => void;
  onRemove: () => void;
}

/**
 * Photo area of the check-in sheet (Look D check-in.dc.html): pick or take a
 * photo, preview it, remove it. HEIC isn't listed in accept, so iPhones hand
 * over a JPEG (task 013 Notes).
 */
export function PhotoPicker({ photo, onPick, onRetry, onRemove }: PhotoPickerProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const inputId = useId();
  const preview = photo.status === "none" ? null : photo.preview;

  return (
    <div className="flex flex-col gap-2">
      {/* Always mounted so "เลือกรูปอื่น" can open the picker directly. */}
      <input
        ref={inputRef}
        id={inputId}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        aria-label="เพิ่มรูป"
        className="peer sr-only"
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = "";
          if (file) onPick(file);
        }}
      />
      {preview ? (
        <div className="relative h-[190px] overflow-hidden rounded-[22px] bg-subtle">
          <img src={preview} alt="รูปที่เลือก" className="size-full object-cover" />
          {photo.status === "uploading" ? (
            <div className="absolute inset-0 flex items-center justify-center bg-ink/40 text-sm font-bold text-white">
              กำลังอัปโหลดรูป…
            </div>
          ) : null}
          <button
            type="button"
            aria-label="ลบรูป"
            onClick={onRemove}
            className="absolute right-2 top-2 flex size-touch items-center justify-center rounded-full bg-ink text-white"
          >
            ✕
          </button>
        </div>
      ) : (
        <label
          htmlFor={inputId}
          className="flex h-[190px] cursor-pointer flex-col items-center justify-center gap-1 rounded-[22px] border-2 border-dashed border-line bg-subtle text-center peer-focus-visible:ring-2 peer-focus-visible:ring-brand"
        >
          <span className="text-[40px] leading-none" aria-hidden="true">
            📷
          </span>
          <span className="font-bold text-ink-strong">เพิ่มรูป</span>
          <span className="text-[13px] text-muted-strong">ถ่ายหรือเลือกจากอัลบั้ม (ไม่บังคับ)</span>
        </label>
      )}
      <span className="text-xs text-muted-strong">📍 ระบบลบข้อมูลตำแหน่ง (GPS) ออกจากรูปก่อนแชร์</span>
      {photo.status === "failed" ? (
        <div role="alert" className="flex flex-col gap-2 rounded-input bg-danger-soft px-4 py-3">
          <p className="m-0 font-bold text-danger-ink">📸⚠️ อัปโหลดรูปไม่สำเร็จ</p>
          {photo.next === "retry" ? null : (
            <p className="m-0 text-sm text-ink-strong">{photo.message}</p>
          )}
          <p className="m-0 text-sm text-ink-strong">
            ยังไม่ได้ Check-in{" "}
            {photo.next === "retry"
              ? "ลองใหม่ หรือ Check-in โดยไม่มีรูป"
              : photo.next === "pick"
                ? "เลือกรูปอื่น หรือ Check-in โดยไม่มีรูป"
                : "Check-in โดยไม่มีรูปได้"}
          </p>
          <div className="flex flex-wrap gap-2">
            <Button intent="secondary" size="sm" onClick={onRemove}>
              ไม่ใส่รูป
            </Button>
            {photo.next === "retry" ? (
              <Button size="sm" onClick={onRetry}>
                ลองใหม่
              </Button>
            ) : photo.next === "pick" ? (
              <Button
                size="sm"
                onClick={() => {
                  inputRef.current?.click();
                }}
              >
                เลือกรูปอื่น
              </Button>
            ) : null}
          </div>
        </div>
      ) : null}
    </div>
  );
}
