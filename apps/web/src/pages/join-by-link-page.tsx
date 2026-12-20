import { JoinByLinkForm } from "@/features/clubs";

/** /account/join: join a club by pasting its invite link (US-4.3 AC9). */
export function JoinByLinkPage() {
  return (
    <>
      <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
        🔗 เข้าร่วม Club
      </h1>
      <JoinByLinkForm />
    </>
  );
}
