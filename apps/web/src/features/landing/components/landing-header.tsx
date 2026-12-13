import { Link } from "react-router-dom";
import { buttonVariants } from "@/components/button";
import { cn } from "@/lib/utils";

export function LandingHeader() {
  return (
    <header className="flex flex-wrap items-center justify-between gap-4 px-2 py-1">
      <div className="flex items-center gap-2.5">
        <span
          aria-hidden="true"
          className="flex size-10 items-center justify-center rounded-[13px] bg-ink-strong text-xl"
        >
          🌱
        </span>
        <span className="text-xl font-extrabold">Tiny Habit Club</span>
      </div>
      <div className="ml-auto flex items-center gap-2.5">
        <Link
          to="/login"
          className={cn(buttonVariants({ intent: "ghost", size: "sm" }), "text-[15px]")}
        >
          เข้าสู่ระบบ
        </Link>
        <Link
          to="/register"
          className={cn(buttonVariants({ size: "sm" }), "px-5 text-[15px] font-extrabold")}
        >
          สมัครฟรี
        </Link>
      </div>
    </header>
  );
}
