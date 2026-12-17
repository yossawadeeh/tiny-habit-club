import { defineConfig, devices } from "@playwright/test";

// E2E only for real-time flows (F9/F10) — the rest is covered by unit tests.
// Starts its own API (migrated, on API_PORT) and Vite (on WEB_PORT) so it
// doesn't clash with `pnpm dev:*`. Needs `docker compose up -d --wait`.
const API_PORT = process.env.E2E_API_PORT ?? "18080";
const WEB_PORT = process.env.E2E_WEB_PORT ?? "15173";

// eslint exception: playwright config requires a default export
export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: "list",
  use: {
    baseURL: `http://localhost:${WEB_PORT}`,
    trace: "retain-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: [
    {
      command: "go run ./cmd/app migrate up && go run ./cmd/app serve",
      cwd: "../api",
      url: `http://localhost:${API_PORT}/health`,
      env: { ...process.env, HTTP_PORT: API_PORT },
      reuseExistingServer: !process.env.CI,
      timeout: 180_000,
    },
    {
      command: `pnpm exec vite --port ${WEB_PORT} --strictPort`,
      url: `http://localhost:${WEB_PORT}`,
      env: { ...process.env, API_PROXY_TARGET: `http://localhost:${API_PORT}` },
      reuseExistingServer: !process.env.CI,
      timeout: 60_000,
    },
  ],
});
