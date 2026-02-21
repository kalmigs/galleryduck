# AGENTS.md

## Go Development Reference
- For any Go code changes, consult `./docs/GO_EFFECTIVE_GUIDE.md` first.
- Treat it as the default style and design guidance for code structure, naming, errors, comments, and concurrency choices.
- For package/module placement decisions, also consult `./docs/STANDARD_PROJECT_LAYOUT.md`.

## Routing Convention
- Serve the web app from root routes (`/` and non-API page paths).
- Keep machine/API endpoints under `/api/*`.
