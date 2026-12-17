import { ChangePasswordForm, useSession } from "@/features/auth";

export function ChangePasswordPage() {
  const temporary = useSession().data?.mustChangePassword === true;
  return (
    <>
      <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
        {temporary ? "🔑 ตั้งรหัสผ่านใหม่" : "🔑 เปลี่ยนรหัสผ่าน"}
      </h1>
      <ChangePasswordForm />
    </>
  );
}
