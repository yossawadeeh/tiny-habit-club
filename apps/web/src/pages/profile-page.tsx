import { ProfileForm, useSession } from "@/features/auth";

export function ProfilePage() {
  const { data: user } = useSession();
  return (
    <>
      <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
        👤 โปรไฟล์ของฉัน
      </h1>
      {user ? <ProfileForm user={user} /> : null}
    </>
  );
}
