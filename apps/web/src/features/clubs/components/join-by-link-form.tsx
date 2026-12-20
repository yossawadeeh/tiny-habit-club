import { useState, type SyntheticEvent } from "react";
import { useNavigate } from "react-router-dom";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { joinPath, parseInviteToken } from "../utils/invite";

const INVALID_LINK = "ลิงก์ไม่ถูกต้อง ลองคัดลอกลิงก์จากเพื่อนอีกครั้ง";

/**
 * Look D: docs/product/mockups/join-by-link.dc.html (US-4.3 AC9). Paste the
 * invite link, go to its join page, which shows the club and handles a dead
 * link, a full club and the 20-club limit. Only the token is read from the
 * text: we never go to the pasted address itself.
 */
export function JoinByLinkForm() {
  const navigate = useNavigate();
  const [text, setText] = useState("");
  const [error, setError] = useState<string | null>(null);

  const onSubmit = (e: SyntheticEvent) => {
    e.preventDefault();
    const token = parseInviteToken(text);
    if (!token) {
      setError(INVALID_LINK);
      return;
    }
    void navigate(joinPath(token));
  };

  return (
    <form
      noValidate
      className="flex flex-col gap-[18px] rounded-card border-[1.5px] border-dashed border-line bg-card p-7"
      onSubmit={onSubmit}
    >
      <p className="m-0 text-[15px] leading-relaxed text-ink">วางลิงก์ที่เพื่อนส่งให้ แล้วกดเข้าร่วม</p>
      <TextField
        label="ลิงก์เชิญ"
        type="text"
        inputMode="url"
        autoComplete="off"
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        placeholder={`${window.location.origin}/join/AbCd1234…`}
        value={text}
        error={error ?? undefined}
        errorRole="alert"
        onChange={(e) => {
          setText(e.target.value);
          setError(null);
        }}
      />
      <div className="flex flex-wrap justify-end gap-2.5">
        <Button type="submit">ดูก่อนเข้าร่วม</Button>
      </div>
    </form>
  );
}
