import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  changeGoal,
  createClub,
  getClub,
  listClubs,
  updateClub,
  type Club,
  type ClubInfoInput,
} from "./clubs-api";
import type { GoalType } from "../utils/goal";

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

/** Club edits return the updated club: refresh its cache entry and the list. */
function useClubMutation<TInput>(id: string, fn: (id: string, input: TInput) => Promise<Club>) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: TInput) => fn(id, input),
    onSuccess: (club) => {
      qc.setQueryData(clubKeys.detail(club.id), club);
      void qc.invalidateQueries({ queryKey: clubKeys.list() });
    },
  });
}

export function useUpdateClub(id: string) {
  return useClubMutation<ClubInfoInput>(id, updateClub);
}

export function useChangeGoal(id: string) {
  return useClubMutation<{ goalType: GoalType; goalTarget: number }>(id, changeGoal);
}
