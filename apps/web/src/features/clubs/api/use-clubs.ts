import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  changeGoal,
  createClub,
  getClub,
  joinClub,
  listClubs,
  previewInvite,
  resetInvite,
  updateClub,
  type Club,
  type ClubInfoInput,
} from "./clubs-api";
import type { GoalType } from "../utils/goal";

export const clubKeys = {
  all: ["clubs"] as const,
  list: () => [...clubKeys.all, "list"] as const,
  detail: (id: string) => [...clubKeys.all, "detail", id] as const,
  invite: (token: string) => [...clubKeys.all, "invite", token] as const,
};

// Club data carries "today" and my check-in, so refetch when the tab comes
// back into view: a page left open overnight catches up (E2).
export function useMyClubs() {
  return useQuery({ queryKey: clubKeys.list(), queryFn: listClubs, refetchOnWindowFocus: true });
}

export function useClub(id: string) {
  return useQuery({
    queryKey: clubKeys.detail(id),
    queryFn: () => getClub(id),
    refetchOnWindowFocus: true,
  });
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

export function useInvitePreview(token: string) {
  return useQuery({
    queryKey: clubKeys.invite(token),
    queryFn: () => previewInvite(token),
    retry: false,
  });
}

export function useJoinClub() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: joinClub,
    onSuccess: (club) => {
      qc.setQueryData(clubKeys.detail(club.id), club);
      void qc.invalidateQueries({ queryKey: clubKeys.list() });
    },
  });
}

export function useResetInvite(id: string) {
  return useClubMutation<undefined>(id, (clubId) => resetInvite(clubId));
}
