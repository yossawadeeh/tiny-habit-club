import path from "node:path";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

// eslint exception: vite config requires a default export
export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    // Same-origin API in dev so httpOnly auth cookies just work.
    proxy: {
      // API_PROXY_TARGET lets the E2E run its own API on another port.
      // The club stream (SSE) passes through unbuffered: the API sends
      // X-Accel-Buffering: no and no compression.
      "/api": {
        target: process.env.API_PROXY_TARGET ?? "http://localhost:8080",
        changeOrigin: false,
      },
    },
  },
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "src"),
    },
  },
});
