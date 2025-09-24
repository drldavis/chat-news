# AGENTS.md

## 🧭 Mission
- Deliver production-ready updates that keep the chat-news service reliable, observable, and easy to maintain.
- Favor clarity and explicitness over cleverness—future agents should immediately understand any decisions you make.

## 🔁 Workflow Expectations
1. Start every task by reviewing `git status` and the most recent commits.
2. Keep changes scoped and purposeful. If a fix uncovers a larger refactor, document it separately instead of bundling everything together.
3. Maintain a clean working tree. Commit only when tests pass and files are formatted.
4. Leave the repository exactly how you found it (no lingering processes, temp files, or uncommitted artifacts).

## 🧹 Coding Standards
- Apply standard Go formatting (`gofmt` or your editor's equivalent) before committing.
- Prefer small, well-named functions over large monoliths. Make dependencies explicit.
- When introducing new packages or significant structs, include a short package or type comment describing the intent.
- Keep logging consistent with the existing structured logging approach (contextual fields over printf-style logs).

## ✅ Testing Protocol
- Run `go test ./...` locally before every commit. Investigate and fix any failures.
- When modifying HTTP handlers or middleware, add or update tests that capture expected status codes and response shapes.
- If you touch database-related code, consider adding store-layer tests that use the existing test helpers or mocks.
- Document any skipped tests or known gaps directly in the PR summary.

## 📝 Documentation Expectations
- Record new configuration knobs, environment variables, or workflows in `PROJECT_ARCHITECTURE.md`.
- Update inline comments when behavior changes so code and comments remain in sync.
- For complex flows, prefer short Markdown diagrams or bullet lists in the relevant docs over dense paragraphs.

## 🔍 Pre-Commit Review Checklist
- [ ] Go formatting applied.
- [ ] Tests added/updated where necessary.
- [ ] `go test ./...` passes locally.
- [ ] Documentation updated (or explicitly confirmed not required).
- [ ] Self-review the diff for clarity and remove debugging noise.

## 📨 Pull Request Guidance
- Summaries should highlight user-facing changes first, followed by internal refactors.
- Testing sections must list every command executed (or note when tests are intentionally omitted and why).
- Call out potential follow-up work so future contributors have clear next steps.
