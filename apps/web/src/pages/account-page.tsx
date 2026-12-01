import { useState } from "react";
import { Avatar } from "@/components/avatar";
import { AccountMenuItems, LogoutDialog, useSession } from "@/features/auth";

/** Mobile "👤 บัญชี" tab: the same actions as the desktop account menu. */
export function AccountPage() {
  const { data: user } = useSession();
  const [confirming, setConfirming] = useState(false);
  if (!user) return null;
  return (
    <>
      <div className="flex items-center gap-3">
        <Avatar name={user.displayName} src={user.avatarUrl} size="lg" />
        <div className="flex min-w-0 flex-col">
          <h1 className="m-0 truncate text-2xl font-extrabold">{user.displayName}</h1>
          <span className="truncate text-sm text-muted">{user.email}</span>
        </div>
      </div>
      <nav aria-label="บัญชี" className="flex flex-col rounded-card bg-card p-2">
        <AccountMenuItems
          onLogout={() => {
            setConfirming(true);
          }}
        />
      </nav>
      {confirming ? (
        <LogoutDialog
          onClose={() => {
            setConfirming(false);
          }}
        />
      ) : null}
    </>
  );
}
