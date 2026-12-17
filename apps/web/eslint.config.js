// deeploy-lab ESLint floor per frontend-module/references/tooling-decision.md:
// type-aware strict + stylistic, jsx-a11y strict, no default exports, import seam,
// type-only imports.
import tseslint from "typescript-eslint";
import jsxA11y from "eslint-plugin-jsx-a11y";

export default tseslint.config(
  { ignores: ["dist/", "node_modules/"] },
  tseslint.configs.strictTypeChecked,
  tseslint.configs.stylisticTypeChecked,
  jsxA11y.flatConfigs.strict,
  {
    languageOptions: {
      parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname },
    },
    rules: {
      "@typescript-eslint/consistent-type-imports": ["error", { fixStyle: "inline-type-imports" }],
      // Allow async/promise-returning handlers on JSX attributes (onSubmit,
      // onClick) — otherwise RHF's `onSubmit={handleSubmit(fn)}` needs a
      // verbose void-wrap. Non-JSX void-return positions are still checked.
      "@typescript-eslint/no-misused-promises": [
        "error",
        { checksVoidReturn: { attributes: false } },
      ],
      "no-restricted-syntax": [
        "error",
        {
          selector: "ExportDefaultDeclaration",
          message: "Use named exports only (deeploy-lab convention).",
        },
        {
          selector: "ExportNamedDeclaration > ExportSpecifier[exported.name='default']",
          message: "Use named exports only (deeploy-lab convention).",
        },
      ],
      // import seam: all network access goes through src/service/
      "no-restricted-imports": [
        "error",
        {
          paths: [
            {
              name: "axios",
              message:
                "Import from @/service/* instead — network access goes through the service layer.",
            },
          ],
          patterns: [
            {
              group: ["@/features/*/*"],
              message:
                "Import via the feature barrel (@/features/<name>); internal files use relative paths.",
            },
          ],
        },
      ],
    },
  },
  {
    files: ["*.config.ts", "*.config.js"],
    extends: [tseslint.configs.disableTypeChecked],
    languageOptions: { parserOptions: { projectService: false, project: null } },
  },
  {
    files: [
      "vite.config.ts",
      "vitest.config.ts",
      "playwright.config.ts",
      "eslint.config.js",
      "commitlint.config.js",
    ],
    rules: { "no-restricted-syntax": "off" },
  },
  {
    files: ["src/service/**"],
    rules: { "no-restricted-imports": "off" },
  },
);
