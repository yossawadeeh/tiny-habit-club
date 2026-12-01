import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createClub, getClub, listClubs } from "./clubs-api";

export const clubKeys = {
  all: ["clubs"] as const,
  list: () => [...clubKeys.all, "list"] as const,
  detail: (id: string) => [...clubKeys.all, "detail", id] as const,
};

export function useMyClubs() {
  return useQuery({ queryKey: clubKeys.list(), queryFn: listClubs });
}

export function useClub(id: string) {
  return useQuery({ queryKey: clubKeys.detail(id), queryFn: () => getClub(id) });
}

export function useCreateClub() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: createClub,
    onSuccess: (club) => {
      qc.setQueryData(clubKeys.detail(club.id), club);
      void qc.invalidateQueries({ queryKey: clubKeys.list() });
    },
  });
}
