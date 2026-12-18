import { useState } from "react";
import { Avatar } from "@/components/avatar";
import { Dialog } from "@/components/dialog";
import { useSession } from "../api/use-session";
import { AccountMenuItems } from "./account-menu";
import { LogoutDialog } from "./logout-dialog";

export interface AccountSheetProps {
  onClose: () => void;
}

/**
 * The phone's account menu (PRD 7.2): a bottom sheet from the "👤 บัญชี" button
 * in the bottom bar, with the same actions as the desktop menu. The /account
 * page stays as the link target without JS state.
 */
export function AccountSheet({ onClose }: AccountSheetProps) {
  const { data: user } = useSession();
  const [confirming, setConfirming] = useState(false);
  if (confirming) return <LogoutDialog onClose={onClose} />;
  if (!user) return null;
  return (
    <Dialog title="บัญชี" onClose={onClose} closeOnBackdrop>
      <div className="flex items-center gap-3">
        <Avatar name={user.displayName} src={user.avatarUrl} />
        <div className="flex min-w-0 flex-col">
          <b className="truncate">{user.displayName}</b>
          <span className="truncate text-sm text-muted">{user.email}</span>
        </div>
      </div>
      <nav aria-label="บัญชี" className="-mx-2 flex flex-col">
        <AccountMenuItems
          onNavigate={onClose}
          onLogout={() => {
            setConfirming(true);
          }}
        />
      </nav>
    </Dialog>
  );
}
