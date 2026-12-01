// Runs from the repo root on staged files.
// ESLint is installed in apps/web, so run it there with absolute paths.
const quote = (files) => files.map((f) => `"${f}"`).join(" ");

export default {
  "apps/web/**/*.{ts,tsx,js,jsx}": (files) => [
    `prettier --write ${quote(files)}`,
    `pnpm --dir apps/web exec eslint --fix ${quote(files)}`,
  ],
  "*.{json,md,yml,yaml}": "prettier --write",
  "apps/api/**/*.go": (files) => [
    `gofmt -w ${quote(files)}`,
    "go -C apps/api vet ./...",
  ],
};
