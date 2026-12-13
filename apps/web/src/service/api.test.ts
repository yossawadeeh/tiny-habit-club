// @vitest-environment jsdom
import axios, { type AxiosAdapter, type InternalAxiosRequestConfig } from "axios";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api, resolveBaseURL } from "@/service/api";

interface Reply {
  status: number;
  data?: unknown;
}

/** Serves api requests from a script of replies per URL, in order. */
function scriptAdapter(script: Record<string, Reply[]>): {
  adapter: AxiosAdapter;
  calls: string[];
} {
  const calls: string[] = [];
  const adapter: AxiosAdapter = (config: InternalAxiosRequestConfig) => {
    const url = config.url ?? "";
    calls.push(url);
    const reply = (script[url] ?? []).shift() ?? { status: 500 };
    const response = {
      status: reply.status,
      statusText: "",
      headers: {},
      config,
      data: reply.data,
    };
    if (reply.status >= 400) {
      return Promise.reject(
        new axios.AxiosError("fail", "ERR_BAD_RESPONSE", config, null, response),
      );
    }
    return Promise.resolve(response);
  };
  return { adapter, calls };
}

const originalAdapter = api.defaults.adapter;
const assign = vi.fn();

beforeEach(() => {
  vi.stubGlobal("location", { pathname: "/clubs/abc", search: "", assign });
});

afterEach(() => {
  api.defaults.adapter = originalAdapter;
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  assign.mockReset();
});

describe("api 401 handling", () => {
  it("refreshes once and retries the request when the access token expired", async () => {
    const { adapter, calls } = scriptAdapter({
      "/auth/me": [{ status: 401 }, { status: 200, data: { ok: true } }],
    });
    api.defaults.adapter = adapter;
    const refresh = vi.spyOn(axios, "post").mockResolvedValue({ status: 200 });

    const res = await api.get("/auth/me");

    expect(res.data).toEqual({ ok: true });
    expect(refresh).toHaveBeenCalledTimes(1);
    expect(calls).toEqual(["/auth/me", "/auth/me"]);
    expect(assign).not.toHaveBeenCalled();
  });

  it("shares one refresh between parallel 401s", async () => {
    const { adapter } = scriptAdapter({
      "/a": [{ status: 401 }, { status: 200 }],
      "/b": [{ status: 401 }, { status: 200 }],
    });
    api.defaults.adapter = adapter;
    const refresh = vi.spyOn(axios, "post").mockResolvedValue({ status: 200 });

    await Promise.all([api.get("/a"), api.get("/b")]);

    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it("sends the user to login with a way back when the session is dead", async () => {
    const { adapter } = scriptAdapter({ "/auth/me": [{ status: 401 }] });
    api.defaults.adapter = adapter;
    vi.spyOn(axios, "post").mockRejectedValue(new Error("401"));

    await expect(api.get("/auth/me")).rejects.toBeTruthy();
    expect(assign).toHaveBeenCalledWith("/login?next=%2Fclubs%2Fabc");
  });

  it("does not try to refresh when login itself returns 401", async () => {
    const { adapter } = scriptAdapter({ "/auth/login": [{ status: 401 }] });
    api.defaults.adapter = adapter;
    const refresh = vi.spyOn(axios, "post");

    await expect(api.post("/auth/login", {})).rejects.toBeTruthy();
    expect(refresh).not.toHaveBeenCalled();
    expect(assign).not.toHaveBeenCalled();
  });
});

describe("api base URL", () => {
  it("falls back to /api when VITE_API_BASE_URL is unset or blank", () => {
    expect(resolveBaseURL(undefined)).toBe("/api");
    expect(resolveBaseURL("")).toBe("/api");
    expect(resolveBaseURL("   ")).toBe("/api");
  });

  it("falls back to /api when VITE_API_BASE_URL is only slashes", () => {
    expect(resolveBaseURL("/")).toBe("/api");
    expect(resolveBaseURL(" // ")).toBe("/api");
  });

  it("uses the configured URL without a trailing slash", () => {
    expect(resolveBaseURL("/api")).toBe("/api");
    expect(resolveBaseURL("https://api.example.com/")).toBe("https://api.example.com");
  });
});
