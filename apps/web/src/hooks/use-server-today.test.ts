import { afterEach, describe, expect, it, vi } from "vitest";
import { api } from "@/service/api";
import { getServerToday } from "./use-server-today";

afterEach(() => {
  vi.restoreAllMocks();
});

describe("getServerToday", () => {
  it("reads today from the API envelope", async () => {
    const get = vi.spyOn(api, "get").mockResolvedValue({
      data: { apiVersion: "1.0.0", data: { item: { today: "2026-11-25" } } },
    });

    await expect(getServerToday()).resolves.toBe("2026-11-25");
    expect(get).toHaveBeenCalledWith("/today");
  });
});
