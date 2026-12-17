import axios from "axios";

/**
 * API base URL from VITE_API_BASE_URL. Trailing slashes are trimmed so
 * `${baseURL}/path` never produces a double slash; a value left blank (or only
 * slashes) counts as unset, so requests never lose the /api prefix.
 */
export function resolveBaseURL(value: string | undefined): string {
  const trimmed = (value ?? "").trim().replace(/\/+$/, "");
  return trimmed === "" ? "/api" : trimmed;
}

/** Base URL of the API ("/api" unless VITE_API_BASE_URL says otherwise). */
export const apiBaseURL = resolveBaseURL(import.meta.env.VITE_API_BASE_URL);
const baseURL = apiBaseURL;

/**
 * Shared singleton axios instance — the only place the app touches the
 * transport layer (fetching-decision.md).
 *
 * Auth model (Vite SPA per fetching-decision.md): the backend sets an
 * httpOnly cookie; `withCredentials: true` makes the browser attach it on
 * every request. No token ever touches JavaScript — nothing to store, no
 * Authorization header to inject, no localStorage.
 */
export const api = axios.create({
  baseURL,
  timeout: 10_000,
  withCredentials: true,
});

// Track our one-time retry on the request config without leaking `any`.
declare module "axios" {
  interface InternalAxiosRequestConfig {
    _retry?: boolean;
  }
}

// Single-flight refresh: concurrent 401s share one refresh round-trip.
// Uses a bare axios call (not `api`) so a failing refresh can't recurse
// through this same interceptor.
let refreshPromise: Promise<RefreshResult> | null = null;

/**
 * How a session refresh went: ok, unauthenticated (the refresh endpoint said
 * 401: the session is dead) or failed (network error, 5xx: try again later).
 */
export type RefreshResult = "ok" | "unauthenticated" | "failed";

/** Renews the access token with the refresh cookie and says why it failed, if it did. */
export async function refreshSessionResult(): Promise<RefreshResult> {
  refreshPromise ??= axios
    // Backend refresh endpoint: POST /api/auth/refresh (task 005).
    .post(`${baseURL}/auth/refresh`, null, { withCredentials: true })
    .then((): RefreshResult => "ok")
    .catch((err: unknown): RefreshResult =>
      axios.isAxiosError(err) && err.response?.status === 401 ? "unauthenticated" : "failed",
    )
    .finally(() => {
      refreshPromise = null;
    });
  return refreshPromise;
}

/** Renews the access token with the refresh cookie; false when it didn't work. */
export async function refreshSession(): Promise<boolean> {
  return (await refreshSessionResult()) === "ok";
}

const PUBLIC_PATHS = ["/", "/login", "/register"];
// A 401 from these means "wrong credentials" or "no session", not "access token expired".
const NO_REFRESH_PATHS = ["/auth/login", "/auth/register", "/auth/refresh", "/auth/logout"];

export function onSessionExpired(): void {
  // Session is dead (refresh failed): go to login and come back afterwards (US-1.2 AC5).
  const { pathname, search } = window.location;
  if (PUBLIC_PATHS.includes(pathname) || pathname.startsWith("/join/")) return;
  window.location.assign(`/login?next=${encodeURIComponent(pathname + search)}`);
}

api.interceptors.response.use(
  (response) => response,
  async (error: unknown) => {
    if (!axios.isAxiosError(error) || error.response?.status !== 401 || !error.config) {
      throw error;
    }
    // Wrong credentials on the login form are a 401 too, but not an expired session.
    const url = error.config.url ?? "";
    if (NO_REFRESH_PATHS.some((p) => url.startsWith(p))) {
      throw error;
    }
    // 401 = session cookie expired (403 is authorization): refresh once,
    // retry once; a second 401 means the session is dead.
    const config = error.config;
    if (config._retry) {
      onSessionExpired();
      throw error;
    }
    if (!(await refreshSession())) {
      onSessionExpired();
      throw error;
    }
    config._retry = true;
    return api(config);
  },
);
