export const chatKeys = {
  all: ["chat"] as const,
  history: (clubId: string) => [...chatKeys.all, "history", clubId] as const,
};
