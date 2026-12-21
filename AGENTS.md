# lazyagent

## Project language

Write all project artifacts in English only. This includes code, identifiers, comments, tests, documentation, OpenSpec changes and specs, diagram labels, review reports, commit messages and pull requests. Translate task descriptions into English when recording them. Use the owner's preferred language for conversation only.

## Start here

Use this file as the single project instruction file for all agents. Do not create a separate Claude instruction file.

Every development task requires a dedicated Git worktree and branch, starting before the OpenSpec proposal. Follow the worktree steps in [WORKFLOW.md](WORKFLOW.md). Keep the primary checkout and other tasks untouched. Read private settings from the primary checkout when needed.

Read [WORKFLOW.md](WORKFLOW.md) before planning or implementing a task. The owner maintains the lazyagent backlog in Notion (read the URL from `.notion.local` when present, otherwise look for the owner’s `lazyagent` page). At session start check the list and relevant comments, then compare with active OpenSpec changes and the working tree. Use the task title because list numbers can move. If unavailable, disclose that and use the request and local specs. Keep private links out of public artifacts. Track unresolved work and decisions in the corresponding Notion item when authorized, otherwise report pending updates.

### Check existing work before every task

Before drafting an OpenSpec proposal or starting implementation, inspect `codex/legacy-work-in-progress` (snapshot `06bb1ae`). It contains unfinished Antigravity discovery, tool capabilities, bulk selection and actions, context health, usage tracking, config entry handling, rendering fixes and tests.

Use `git show --stat 06bb1ae` to find relevant paths, then `git show 06bb1ae -- <path>` to inspect their changes without switching branches. If the snapshot is missing, fetch it with `git fetch origin codex/legacy-work-in-progress`. If unavailable, report that and continue from current code.

Compare relevant work with current main and the task requirements. Note what can be reused in the proposal. Start from current main in the task worktree and adapt only the approved parts with tests. Keep the snapshot intact and never merge it wholesale.

### Development workflow

Every development task gets its own OpenSpec change and two Mermaid diagrams in proposal.md (Today and After), including fixes and small changes. Verify against code, run `sh openspec/check.sh <change-id>` and share the English proposal and requirements with the owner. Wait for explicit approval before implementation. Reconfirm scope changes. Verify locally, review the diff, write review.md and check GitHub CI. The owner controls merge to main. Archive only after merge. These gates also apply when using generated skills.

## Release versions

Every merged bug fix or feature requires a new application release. Follow [Release versioning](WORKFLOW.md#release-versioning). Record the current and proposed tags in the PR, then verify the release after merge. Report any outstanding release and its blocker explicitly.

## Build / run

```bash
go run ./cmd/lazyagent           # run against real adapters (Claude / Codex / Gemini / Antigravity)
go run ./cmd/lazyagent --mock    # run against the mock source (useful when ~/.claude etc. are empty)
go build ./cmd/lazyagent         # produces ./lazyagent
go vet ./...
```

See `go.mod` for the module and Go toolchain. Place `*_test.go` next to the package they cover and run tests on Linux only. Use the GitHub Actions `ubuntu-slim` jobs when working from macOS.

## Architecture

The TUI is a single bubbletea `Model` with a flat `[]Item` list as the data backbone; everything else (tree, filter, detail panel, overlays) is derived state.

### Data flow

1. `cmd/lazyagent/main.go` detects a project root (`detectProject`) by looking for any of `.claude`/`.codex`/`.gemini`/`.agents`/`.mcp.json`/`{CLAUDE,AGENTS,GEMINI}.md` in cwd. **Local-scope items must not appear when `projectDir == ""`** — adapters enforce this and the TUI hides empty Local sections.
2. Each `sources.Source` adapter (`internal/sources/{claude,codex,gemini,antigravity,lazyagent,mock}`) implements `List(ctx, projectDir) []Item`. Adapters return a flat list; the TUI groups by Origin → Kind → Scope.
3. `internal/tui/app.go::Model.loadCmd` aggregates all sources into `m.items`, then `rebuildTree()` produces the visible flat `[]node` for rendering.

### Item model (`internal/model/item.go`)

`Item` is the unified currency. Three orthogonal axes: `Origin` (tool), `Kind` (Skill/Agent/MCP/Prompt/Memory), `Scope` (Global/Local). Storage encoding matters for actions:

- `StorageFile` — single file at `Item.Path`.
- `StorageDir` — directory at `filepath.Dir(Item.Path)` (e.g. a Skill folder containing `SKILL.md` + assets).
- `StorageEntry` — entry inside a shared config file (e.g. `mcpServers/<name>` in `.claude.json`); `ConfigKey` is the slash-separated path inside the config.

For `StorageEntry` items the adapter also fills `RawJSON` and/or `RawTOML` so the detail panel's `t` toggle can show the entry in either format. **When adding a new config-shaped item type, populate both Raw fields if you want the toggle to work.**

### Actions (`internal/actions/`)

The single user-facing write action is `actions.Place`. Place ensures the item's bytes live exactly once in the **library** (`~/.lazyagent/library/<kind>/<name>/<body>`, formerly the "shared store") and projects them back to whichever `(Origin, Scope)` cells the user picked. Promotion is implicit: a per-tool item placed for the first time has its bytes moved into the library, and the tool-side path becomes a symlink (or copy on cloud-synced volumes). `actions.Delete` removes the on-disk artifact for an item; `deleteEntry` handles `StorageEntry` shapes.

The legacy `actions.Copy / Move / Share / Reshare / CrossCopy` entry points are gone — `Place` is the only public write path. `actions/sync.go` (`SyncAll` / `ApplyPlan` for `library sync`) and `actions/resync.go` route through `Place` directly. Per-tool routing helpers (`skillRoot`, `toolRoot`, `memoryTargetPath`, `projectionPath`) live in `share.go` and are shared with `Place`.

`StorageEntry` items (MCP servers, Codex profiles, hooks) skip the library and project tool-to-tool inside `Place` via `placeEntry` (see `place.go`). Check `CanPlaceEntryTo` and the corresponding routing code before assuming cross-tool support.

## TUI state machine (`internal/tui/app.go`)

`Update` is a layered switch on modal state. Inspect the current handler order before adding a mode. Earlier branches swallow input. Cover navigation, confirmation and cancellation in tests.

The glamour-rendered markdown is cached in `m.glamourCache` keyed by `path|format|width` so resize and format-toggle are cheap. Cache is wiped on reload (`r`) and on item-targeted writes; if you add a new write action, also evict matching cache entries.

### Adding a new source

1. Create `internal/sources/<tool>/<tool>.go` with a `Source` struct implementing `List`.
2. Wire it in `cmd/lazyagent/main.go::main` (real-mode adapter list).
3. If the new tool needs a new memory-file name, add it to `detectProject` markers.
4. If the layout is *not* parallel between global and local, add a special case in `internal/actions/share.go::projectionPath` (the function `Place` and `Resync` consult).

### Adding a new Kind

1. Add the constant + `String()` case in `internal/model/item.go`.
2. Extend `defaultExpanded()` and `kindOrder` in `internal/tui/app.go::rebuildTree` so the new section appears in the tree.
3. Update help text in `helpText()` if the new Kind needs special keys.
