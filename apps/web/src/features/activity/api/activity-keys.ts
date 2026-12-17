export const activityKeys = {
  all: ["activities"] as const,
  feed: (clubId: string) => [...activityKeys.all, "feed", clubId] as const,
};
