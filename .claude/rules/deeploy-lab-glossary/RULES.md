# deeploy-lab Grounding (onboarding v0.1)

Onboarding context for how the deeploy-lab team talks about the codebase,
injected at the start of every session. Keep this short — it costs context
every time. Pairs with `deeploy-lab-frontend-grounding` (structural
conventions) — install both together.

**Precedence:** this is a default you may override. Your personal
`~/.claude/CLAUDE.md` and each repo's own CLAUDE.md take precedence where
they conflict.

## Vocabulary

- **"Feature"** is the word the team actually uses in conversation
  ("add it to the billing feature"). Structurally, `/src/features/` is
  domain-driven design — each feature folder is a bounded context — the
  team just doesn't call it "domain."
