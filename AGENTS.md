# Agent instructions

## After every code change

Before finishing a task that changes code, run all of these installed skills
against the diff versus `main`, apply their fixes, and re-verify
(`gofmt -l .`, `go vet ./...`, `go build ./...`, `go test ./...`; use
`go test -race ./...` when touching `internal/emotes` or other concurrent
code, per `TEST_PLAN.md`):

- `deslop` — remove AI-generated slop introduced in the branch; keep edits
  minimal and behavior unchanged.
- `thermo-nuclear-code-quality-review` — strict structural review of the
  diff; fix blockers (spaghetti branching, unnecessary wrappers/casts,
  wrong-layer logic, missed simplifications) rather than only noting them.
- `migrate-oxlint-config` — first check applicability: only run the actual
  migration when JS/TS sources or a JS lint setup (`package.json`, oxlint,
  vite config) are present. This is a Go-only project, so evaluate and
  report it as not applicable instead of adding a JS toolchain.

For manual end-to-end checks of the TUI, follow
`.cursor/skills/verify-tuiwatchers/SKILL.md` (tmux-driven, isolated
`XDG_CONFIG_HOME`). Never run the app against the real
`~/.config/tuiwatchers/tokens.json`, and never expose tokens from
`tokens.json` or `.env` in logs, diffs, or summaries.

Report the outcome of each skill in the final summary.
