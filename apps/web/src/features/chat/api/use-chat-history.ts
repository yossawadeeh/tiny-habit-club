import { useInfiniteQuery } from "@tanstack/react-query";
import { getChatMessages } from "./chat-api";
import { chatKeys } from "./chat-keys";

/** The club's chat history: the latest 50 first, fetchNextPage loads the 50 before them (US-10.1 AC8). */
export function useChatHistory(clubId: string) {
  return useInfiniteQuery({
    queryKey: chatKeys.history(clubId),
    queryFn: ({ pageParam, signal }) => getChatMessages(clubId, pageParam, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextBefore ?? undefined,
    // Live messages come over the socket; a refetch only on resync.
    staleTime: Infinity,
  });
}
