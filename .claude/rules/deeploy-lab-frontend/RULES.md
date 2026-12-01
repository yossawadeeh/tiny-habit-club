# deeploy-lab Frontend Grounding (onboarding v0.3)

## Structure

```
src/
├── pages/                   # route-level page composition (Next.js: this is app/ instead — never
│                            #   create pages/ in a Next project, that's the legacy Pages Router)
├── features/
│   └── {feature-name}/     # e.g. billing, auth, checkout (illustrative — confirm actual names)
│       ├── api/            # feature-owned data layer (transport + data hooks per action)
│       ├── components/     # feature-local UI
│       ├── hooks/          # feature-local hooks (non-data)
│       ├── types/          # feature-local types
│       ├── utils/          # feature-local helpers + zod schemas
│       ├── store/          # feature-local state — never shared across features
│       └── index.ts        # public barrel — only import path for outside layers
├── service/                # shared singleton API client (axios + interceptors); feature-specific
│                           #   calls live in that feature's api/
├── components/             # shared UI, flat, sibling to features/
├── hooks/                  # shared hooks, flat, sibling to features/
├── types/                  # shared types, flat, sibling to features/
├── lib/                    # shared utilities (e.g. cn()), flat, sibling to features/
└── style/                  # global styling — main.css entry point
```

- Each `features/{feature-name}/` is isolated: no direct imports between
  sibling features (e.g. `features/billing` must not import from
  `features/checkout/components`).
- Reuse across features goes through the shared flat folders
  (`src/components`, `src/hooks`, `src/types`, `src/lib`) or `src/service` —
  never through another feature's internals.
- There is no shared `store/` — state stays feature-owned by design.
- Route-level page views live in `pages/`, never inside `features/{name}/` —
  pages compose feature components; business logic stays in the feature.

These rules are the standing summary. The full standard — placement steps plus
the team's default decisions (routing, fetching, styling, state, forms, repo
tooling, component conventions) — lives in the **frontend-module** skill
(`task skills:frontend-module`); install it alongside these rules.
