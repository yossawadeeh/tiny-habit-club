import { type QueryClient, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo } from "react";
import { trimText } from "@/lib/text";
import { toApiError } from "@/service/api-error";
import {
  changeGoal,
  createClub,
  deleteClub,
  getClub,
  joinClub,
  leaveClub,
  listClubs,
  listMembers,
  previewInvite,
  removeMember,
  resetInvite,
  updateClub,
  type Club,
  type ClubInfoInput,
  type ClubList,
  type Member,
} from "./clubs-api";
import type { GoalType } from "../utils/goal";

export const clubKeys = {
  all: ["clubs"] as const,
  list: () => [...clubKeys.all, "list"] as const,
  detail: (id: string) => [...clubKeys.all, "detail", id] as const,
  invite: (token: string) => [...clubKeys.all, "invite", token] as const,
  members: (id: string) => [...clubKeys.all, "members", id] as const,
  /** Mutation key of leaving the club: lets the club page tell its own leave from another tab's. */
  leave: (id: string) => [...clubKeys.all, "leave", id] as const,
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
      // A rejoin is a new membership: nothing cached from the old one (e.g.
      // yesterday's canBackdate) may show.
      forgetClub(qc, club.id);
      qc.setQueryData(clubKeys.detail(club.id), club);
      void qc.invalidateQueries({ queryKey: clubKeys.list() });
    },
  });
}

export function useResetInvite(id: string) {
  return useClubMutation<undefined>(id, (clubId) => resetInvite(clubId));
}

/**
 * Drops every cached query about one club, whichever feature owns it (club
 * detail, ["check-ins", "day", id], ["progress", "club", id], …): their keys
 * all carry the club id.
 */
function forgetClub(qc: QueryClient, id: string) {
  qc.removeQueries({ predicate: (q) => q.queryKey.includes(id) });
}

/**
 * The club is gone for me: it leaves my list at once and everything cached
 * about it is dropped, so going back to its URL asks the server (now 404).
 */
function dropClub(qc: QueryClient, id: string) {
  unlistClub(qc, id);
  forgetClub(qc, id);
}

/** Takes the club out of my list (left menu and Home) and checks the list with the server. */
function unlistClub(qc: QueryClient, id: string) {
  qc.setQueryData<ClubList>(clubKeys.list(), (list) =>
    list ? { ...list, clubs: list.clubs.filter((c) => c.id !== id) } : list,
  );
  void qc.invalidateQueries({ queryKey: clubKeys.list() });
}

/**
 * The club is gone for me while its page is open (I left in another tab, was
 * removed, or it was deleted — task 049): unlist() takes it out of my list at
 * once; forget() drops everything cached about it, for when the page closes.
 */
export function useClubGone(id: string) {
  const qc = useQueryClient();
  return useMemo(
    () => ({
      unlist: () => {
        unlistClub(qc, id);
      },
      forget: () => {
        forgetClub(qc, id);
      },
    }),
    [qc, id],
  );
}

/** Runs fn; CLUB_NOT_FOUND means it already happened (e.g. in another tab): same outcome. */
async function ignoreClubNotFound(fn: () => Promise<void>) {
  try {
    await fn();
  } catch (err) {
    if (toApiError(err).code !== "CLUB_NOT_FOUND") throw err;
  }
}

export function useLeaveClub(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationKey: clubKeys.leave(id),
    mutationFn: () => ignoreClubNotFound(() => leaveClub(id)),
    onSuccess: () => {
      dropClub(qc, id);
    },
  });
}

/**
 * Owner deletes the club (US-5.3) with the typed name, trimmed ([C #39]).
 * Members with the club open are told at once over its stream (task 049).
 */
export function useDeleteClub(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (name: string) => ignoreClubNotFound(() => deleteClub(id, trimText(name))),
    onSuccess: () => {
      dropClub(qc, id);
    },
  });
}

export function useMembers(id: string) {
  return useQuery({ queryKey: clubKeys.members(id), queryFn: () => listMembers(id) });
}

/**
 * Owner removes a member (US-5.2). The returned club carries the new member
 * count and, if reset, the new invite link; every other query about the club
 * is refetched so the removed member drops out. If the member is already gone
 * (MEMBER_NOT_FOUND) the list is refetched so the row disappears.
 */
export function useRemoveMember(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ memberId, resetInvite }: { memberId: string; resetInvite: boolean }) =>
      removeMember(id, memberId, resetInvite),
    onSuccess: (club, { memberId }) => {
      qc.setQueryData(clubKeys.detail(club.id), club);
      qc.setQueryData<Member[]>(clubKeys.members(id), (list) =>
        list?.filter((m) => m.id !== memberId),
      );
      // Everything else about this club (today card, progress, …) now counts one fewer.
      void qc.invalidateQueries({ predicate: (q) => q.queryKey.includes(id) });
      void qc.invalidateQueries({ queryKey: clubKeys.list() });
    },
    onError: (err) => {
      if (toApiError(err).code === "MEMBER_NOT_FOUND") {
        void qc.invalidateQueries({ queryKey: clubKeys.members(id) });
        void qc.invalidateQueries({ queryKey: clubKeys.detail(id) });
      }
    },
  });
}
