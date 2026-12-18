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
      // X-Accel-Buffering: no and no compression. ws: the club WebSocket
      // (task 039) upgrades through here too; Host is kept (changeOrigin
      // false), so the API's same-origin check passes.
      "/api": {
        target: process.env.API_PROXY_TARGET ?? "http://localhost:8080",
        changeOrigin: false,
        ws: true,
      },
    },
  },
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "src"),
    },
  },
});
