import path from "node:path";
import { defineConfig } from "vitest/config";

// eslint exception: vitest config requires a default export
export default defineConfig({
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "src"),
    },
  },
  test: {
    include: ["src/**/*.test.{ts,tsx}"],
    environment: "node",
  },
});
