# Developing lazyagent with OpenSpec

Write all code and project artifacts in English only, including specifications, diagrams, reports, commit messages and pull requests. Translate non-English backlog items when writing proposals.

Every feature, fix, refactor and infrastructure task has one OpenSpec change, including small changes. Each independent task gets its own pair of diagrams. Checkboxes within a change describe steps toward the same outcome. Reading code, discussing ideas and maintaining the workflow itself need no product change.

## Start from the task

Use the owner's Notion list, a direct request or a public issue. Record the task title and any public issue in the proposal. Look for matching work in `openspec/changes/`, archived decisions, `openspec/specs/` and [ARCHITECTURE.md](ARCHITECTURE.md). Check the actual code and tests, including uncommitted work. State discrepancies before proposing a change.

## One worktree per task

Before writing the proposal, run `git worktree list`. Resume the existing worktree for this task if present. Otherwise create a dedicated branch and sibling worktree from current main. Replace the example ID with the task's OpenSpec ID.

```sh
id=improve-startup
git fetch origin main
git worktree add -b "codex/$id" "../lazyagent-$id" origin/main
cd "../lazyagent-$id"
git status --short --branch
```

Keep the proposal, implementation, tests, review and PR fixes in that worktree. Never share a worktree between independent tasks or change the primary checkout to switch tasks. Read the ignored `.notion.local` in the primary checkout if needed. After merge and archive, check for uncommitted and unpushed work before removing the dedicated worktree from the primary checkout with `git worktree remove "../lazyagent-$id"`. Never force removal.

Use OpenSpec CLI (tested with 1.16.0). In a new worktree run `openspec init --tools agents,claude --no-animation` to generate optional local skills. Keep the versioned config. Use the proposal skill or the CLI from the task worktree root.

```sh
openspec list
openspec new change "$id"
openspec instructions proposal --change "$id"
```

Choose a verb-led kebab-case ID. Run `openspec instructions` for each remaining artifact with the same change ID. Keep everything under `openspec/changes/<change-id>/`.

## Describe the change before coding

Start `proposal.md` with the following structure. This example illustrates a possible startup change. It carries no approval.

## Today

```mermaid
flowchart LR
    A["Model.loadCmd"] -->|calls each List in order| B["Sources"]
    B -->|all results collected| C["itemsLoadedMsg"]
    C -->|replace items| D["Model.Update"]
```

## After

```mermaid
flowchart LR
    A["Model.loadCmd (changed)"] -->|starts source loads| B["Sources"]
    B -.->|removed aggregate path| C["itemsLoadedMsg"]
    C -.->|removed replacement| D["Model.Update (changed)"]
    B -->|one result per source| E["sourceLoadedMsg (new)"]
    E -->|merge current load| D
```

Draw Today from evidence before writing requirements. For a new capability show where the current flow stops. Keep IDs, placement and edge meanings comparable. Mark new and changed elements and draw removed paths dashed. Preview both diagrams and check the labels against the code.

Follow the diagrams with a Names table (identifier, location, type, values, default). Flag proposed names. Cover why, what changes, affected capabilities, impact, constraints, acceptance criteria, exclusions, rollback and owner decisions. Classify risk as green for documentation, yellow for ordinary code and tests, red for destructive writes, sensitive data, CI, releases or agent rules. List red paths.

- `specs/<capability>/spec.md` records observable requirements. Use ADDED for behavior first specified here, even if already implemented. MODIFIED includes the full replacement requirement and scenarios. Explain removals and migration. Give each requirement a SHALL statement and at least one `#### Scenario:` with WHEN and THEN. Cover failures.
- `design.md` records choices, tradeoffs and recovery. A short rationale suffices for simple changes.
- `tasks.md` maps numbered checkboxes to requirements and their tests. Keep post-merge follow-up in the backlog.

**First approval.** Run `sh openspec/check.sh <change-id>`. It checks artifact presence, diagram fences and strict OpenSpec validation. It cannot evaluate diagram accuracy or approval. Present the English diagrams, requirements, risks and open decisions. Discuss them in the owner’s preferred language in chat. Wait for explicit approval before changing implementation or tests. If scope changes, revise the artifacts, validate and get renewed approval.

## Implement and verify

Work through approved tasks and tick each after verification. Use focused unit tests for logic, functional tests across package boundaries and end-to-end checks of user-visible flows. Explain inapplicable layers. Use temporary homes and projects for writes. For a defect found in a PR or on main, document the cause and missed check, reproduce it and add a regression test or equivalent preventive check.

```sh
go vet ./...
go build ./...
# On Linux only. From macOS use the GitHub Actions test job.
go test ./... -race -count=1
sh openspec/check.sh "$id"
```

Verify every scenario against the implementation and test evidence. Perform a separate local agent review of the diff before opening a PR. Include security review for code and infrastructure, especially file loss, symlink targets, secrets and CI permissions. Fix blockers and rerun affected checks.

Write `review.md` beside the proposal and refresh it after fixes.

- **Verdict** gives readiness, risk and red paths. Include an as-built diagram if the implementation differs from After.
- **Questions for the owner** lists unresolved decisions and residual risks, or explicitly says none.
- **Checked** maps requirements to tests, documents changed or removed tests, review findings, skipped checks, CI results and rollback.

**Second approval.** Link the artifacts in the PR to main. Check GitHub CI on the latest commit. Resolve review findings and repeat verification after fixes. The owner reviews the report and red paths and controls merge once checks are green.

## Release versioning

Every merged bug fix or new feature requires a version bump. The application version comes from the Git tag that GoReleaser embeds in the binary. The Go version in `go.mod` identifies the compiler.

| Change | Bump | Example |
| --- | --- | --- |
| Backward-compatible fix, including a security fix | Patch | `v0.6.1` → `v0.6.2` |
| Backward-compatible feature | Minor, reset patch | `v0.6.1` → `v0.7.0` |
| Breaking change | Agree on the version with the owner before merge | Document migration steps |

Use the highest applicable bump for a single PR containing multiple changes. Documentation, tests and tooling changes alone need no application release.

1. Before merge, check remote tags and the latest published GitHub release. Record the previous tag, proposed tag and reason in the PR and OpenSpec review. Recheck after any intervening merge. If a tag exists without a successful release, investigate that run before selecting another tag.
2. After merge, verify green CI on the exact merged commit on `main`. With release authorization, tag that commit and push only the new tag. Never reuse or move a published tag. Pushing a `v*` tag triggers the release workflow, including Homebrew publication.
3. Verify the release workflow, GitHub release, downloadable artifacts and Homebrew formula. Record the release URL with the task. Until publication succeeds, report the task as merged with release pending, including the intended version and any missing approval or failed step.

## After merge

Complete the [release checks](#release-versioning) for fixes and features before archiving.

Confirm every checkbox is complete and explain any agreed omissions. Archive with `openspec archive <change-id>`, inspect the merged specs, replace placeholder purposes and run `openspec validate --all --strict`. Update architecture documentation for changed flows and include the archive in a follow-up docs commit. Reconcile remaining work with the owner's backlog.
