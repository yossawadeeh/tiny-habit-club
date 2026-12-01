import axios from "axios";

// Trailing slash trimmed so `${baseURL}/path` never produces a double slash.
const baseURL = (import.meta.env.VITE_API_BASE_URL ?? "/api").replace(/\/+$/, "");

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
let refreshPromise: Promise<boolean> | null = null;

async function refreshSession(): Promise<boolean> {
  refreshPromise ??= axios
    // Backend refresh endpoint: POST /api/auth/refresh (issue 005).
    .post(`${baseURL}/auth/refresh`, null, { withCredentials: true })
    .then(() => true)
    .catch(() => false)
    .finally(() => {
      refreshPromise = null;
    });
  return refreshPromise;
}

const PUBLIC_PATHS = ["/", "/login", "/register"];

function onSessionExpired(): void {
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
    if (
      error.config.url?.startsWith("/auth/login") ||
      error.config.url?.startsWith("/auth/register")
    ) {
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
