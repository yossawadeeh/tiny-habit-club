import { useNavigate } from "react-router-dom";
import { useToast } from "@/components/toast";
import { CreateClubForm } from "@/features/clubs";

export function CreateClubPage() {
  const navigate = useNavigate();
  const toast = useToast();
  return (
    <>
      <div className="flex flex-col gap-1.5">
        <span className="text-[15px] text-muted">เริ่ม Habit ใหม่ 🌱</span>
        <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
          สร้าง Club ใหม่
        </h1>
      </div>
      <CreateClubForm
        onCreated={(club) => {
          toast.show("สร้าง Club แล้ว");
          void navigate(`/clubs/${club.id}`);
        }}
      />
    </>
  );
}
