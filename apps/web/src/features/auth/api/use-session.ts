import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { clearTabDrafts } from "@/lib/tab-drafts";
import { isUnauthorizedError } from "@/service/api-error";
import {
  changePassword,
  fetchMe,
  login,
  logout,
  register,
  removeAvatar,
  updateProfile,
  uploadAvatar,
  type CurrentUser,
} from "./auth-api";

export const authKeys = {
  all: ["auth"] as const,
  me: () => [...authKeys.all, "me"] as const,
};

/**
 * The signed-in user, or null when not signed in.
 * 401 is an answer ("not signed in"), not an error to retry.
 */
export function useSession() {
  return useQuery({
    queryKey: authKeys.me(),
    queryFn: async (): Promise<CurrentUser | null> => {
      try {
        return await fetchMe();
      } catch (err) {
        if (isUnauthorizedError(err)) return null;
        throw err;
      }
    },
    staleTime: 5 * 60_000,
    retry: false,
  });
}

export function useLogin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: login,
    onSuccess: (user) => {
      qc.setQueryData(authKeys.me(), user);
    },
  });
}

export function useRegister() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: register,
    onSuccess: (user) => {
      qc.setQueryData(authKeys.me(), user);
    },
  });
}

/**
 * Logs out this device. Clears all cached data, and what the tab kept for
 * this user (unsent chat messages), so nothing from the old session shows.
 */
export function useLogout() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: logout,
    onSettled: () => {
      qc.clear();
      clearTabDrafts();
      qc.setQueryData(authKeys.me(), null);
    },
  });
}

/** A successful change also lifts the "set a new password" requirement (US-12.1 AC4). */
export function useChangePassword() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: changePassword,
    onSuccess: () => {
      qc.setQueryData<CurrentUser | null>(authKeys.me(), (user) =>
        user ? { ...user, mustChangePassword: false } : user,
      );
    },
  });
}

/** Profile changes return the updated user; put it straight into the session cache. */
function useUserMutation<TInput>(fn: (input: TInput) => Promise<CurrentUser>) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: fn,
    onSuccess: (user) => {
      qc.setQueryData(authKeys.me(), user);
    },
  });
}

export function useUpdateProfile() {
  return useUserMutation(updateProfile);
}

export function useUploadAvatar() {
  return useUserMutation(uploadAvatar);
}

export function useRemoveAvatar() {
  return useUserMutation(removeAvatar);
}
