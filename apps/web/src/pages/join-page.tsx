import { useParams, useSearchParams } from "react-router-dom";
import { useSession } from "@/features/auth";
import { JoinClub } from "@/features/clubs";

/** /join/:token — public; joins right away when signed in (US-4.3). */
export function JoinPage() {
  const { token = "" } = useParams();
  const [params] = useSearchParams();
  const session = useSession();
  if (session.isPending) return null;
  return (
    <div className="mx-auto flex max-w-[480px] flex-col gap-[18px]">
      <div className="flex items-center gap-2.5">
        <span
          aria-hidden="true"
          className="flex size-[34px] items-center justify-center rounded-[11px] bg-sun text-lg"
        >
          🌱
        </span>
        <span className="font-extrabold">Tiny Habit Club</span>
      </div>
      <JoinClub
        token={token}
        signedIn={Boolean(session.data)}
        autoJoin={params.get("auto") === "1"}
      />
    </div>
  );
}
