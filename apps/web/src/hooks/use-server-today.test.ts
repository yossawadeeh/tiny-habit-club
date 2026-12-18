// @vitest-environment jsdom
import { createElement, type ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { act, renderHook, waitFor } from "@testing-library/react";
import { focusManager, QueryClientProvider } from "@tanstack/react-query";
import { api } from "@/service/api";
import { makeQueryClient } from "@/lib/query-client";
import { getServerToday, useServerToday } from "./use-server-today";

afterEach(() => {
  vi.restoreAllMocks();
  focusManager.setFocused(undefined);
});

function envelope(today: string) {
  return { data: { apiVersion: "1.0.0", data: { item: { today } } } };
}

describe("getServerToday", () => {
  it("reads today from the API envelope", async () => {
    const get = vi.spyOn(api, "get").mockResolvedValue(envelope("2026-11-25"));

    await expect(getServerToday()).resolves.toBe("2026-11-25");
    expect(get).toHaveBeenCalledWith("/today");
  });
});

describe("useServerToday", () => {
  it("asks the server again when the window regains focus after midnight (E2)", async () => {
    const get = vi
      .spyOn(api, "get")
      .mockResolvedValueOnce(envelope("2026-11-25"))
      .mockResolvedValueOnce(envelope("2026-11-26"));
    const client = makeQueryClient();
    const wrapper = ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client }, children);

    const { result } = renderHook(() => useServerToday(), { wrapper });
    await waitFor(() => {
      expect(result.current.data).toBe("2026-11-25");
    });

    // The page sat open past midnight: the cached day is now stale.
    const later = Date.now() + 10 * 60_000;
    vi.spyOn(Date, "now").mockReturnValue(later);
    act(() => {
      focusManager.setFocused(false);
      focusManager.setFocused(true);
    });

    await waitFor(() => {
      expect(result.current.data).toBe("2026-11-26");
    });
    expect(get).toHaveBeenCalledTimes(2);
  });
});
