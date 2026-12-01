import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { isUnauthorizedError } from "@/service/api-error";
import { fetchMe, login, register, type CurrentUser } from "./auth-api";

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
