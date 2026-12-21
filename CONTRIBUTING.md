# Contributing to lazyagent

Thanks for your interest. This document covers the practical bits — for the *why* of the project, see [`VISION.md`](VISION.md).

## Before you start

1. **Skim `VISION.md`.** Feature requests outside the documented scope are usually closed; opening an issue first saves both of us time on a PR that won't merge.
2. **Follow the [OpenSpec workflow](WORKFLOW.md)** for every development task. Include Today and After diagrams and get maintainer approval before coding.
3. **One concern per PR.** A bug fix and an unrelated refactor in the same PR will be asked to split.

## Local development

Requirements: Go 1.27.5+ (the version pinned in `go.mod`).

```bash
git clone https://github.com/mi-subbotin/lazyagent
cd lazyagent
go build ./...
go vet ./...
# On Linux only
go test ./... -race -count=1
```

Run against your real config:

```bash
go run ./cmd/lazyagent
```

Run against the bundled mock source (handy when `~/.claude` etc. are empty):

```bash
go run ./cmd/lazyagent --mock
```

For UI iteration in a project that has tool markers (`.claude/`, `.codex/`, `.gemini/`, `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.mcp.json`), `cd` into the project before launching — local-scope items only appear when `lazyagent` detects a project root.

## Architecture

Read [`ARCHITECTURE.md`](ARCHITECTURE.md) for the codebase tour. Short version:

- `cmd/lazyagent` — entrypoint and project-root detection.
- `internal/sources/{claude,codex,gemini,mock}` — per-tool adapters returning a flat `[]Item`.
- `internal/model` — the `Item` type that everything else operates on.
- `internal/actions` — `Place`, `Delete`, `Resync` and related operations.
- `internal/store` — the canonical shared store under `~/.lazyagent/library/`.
- `internal/tui` — the bubbletea `Model`, all rendering and key handling.

When adding a new source or a new `Kind`, the architecture doc has a short checklist.

## Tests

- Unit tests live next to the package they cover (`*_test.go`).
- Use the standard `testing` package; `testify/require` is fine for assertions if it makes the test clearer.
- Golden files go in `testdata/`.
- New behaviour gets a test. Bug fixes get a regression test that fails before the fix and passes after.

CI runs `go vet`, `go build`, `go test -race -count=1` and `govulncheck ./...` on GitHub-hosted Linux (ubuntu-slim).

## Style

- Prefer existing patterns in the file you're editing over importing new conventions.
- No comments that re-state the code. Reserve comments for non-obvious *why*.
- No emojis in source files unless they were already there for a reason (badge labels, etc.).
- Keep TUI key bindings consistent with the rest of the app — if you add a new key, update `helpText()` and the README.

## Pull requests

- Fill in the PR template; the checklist is short on purpose.
- Link the OpenSpec proposal and review, plus any public GitHub issue.
- A reviewer may ask for a rebase rather than a merge commit — `main` history is linear.

## Reporting security issues

See [`SECURITY.md`](.github/SECURITY.md). Please use GitHub's private vulnerability reporting, not a public issue.

## Code of conduct

Participation in this project is governed by the [Contributor Covenant](CODE_OF_CONDUCT.md). By contributing, you agree to abide by it.
