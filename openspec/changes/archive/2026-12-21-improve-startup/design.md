## Context

Before starting the TUI, cmd/lazyagent/main.go initializes the library, maintains the cache and checks the project index. In the original internal/tui/app.go flow, Model.Init called loadCmd and View displayed only loading... until itemsLoadedMsg arrived.

## Goals / Non-Goals

Make the first available items usable regardless of other source or analysis delays. Measure first usable results and full readiness on identical inputs. Index redesign, adapter internals and new disk caches are outside this change.

## Decisions

1. Start one command per configured source in Init. A single command waiting for parallel scans would still hide fast results. Keep the existing allLocal traversal without extra workers per project.
2. Model.Update owns the results. Indexed slots preserve configured order. Count each response once, including errors and empty results. Finish immediately for zero sources. Surface source failures alongside available items.
3. Rebuild the tree on new items. Restore selection by itemDupKey and retain filters and expansion state. Only allow safe navigation, retry and exit while incomplete. Hide unverified badges.
4. Run library checks, EnrichSessionCwds, duplicates.Find and usage.LoadLastSeen once on a private snapshot including mutable nested fields. Preserve best-effort check behavior and clear dependent render caches when final results arrive.
5. Start at generation zero. Increment before every reload and validate both partial and final messages. Cancel obsolete work where possible and serialize access to writable caches. Retain successful results even if another source fails again on retry.

## Risks / Trade-offs

- Concurrent reads increase disk pressure. Compare fresh and warm launches and review adapter caches. Discuss delays before Init separately before expanding scope.
- Rebuilding the tree can move the cursor. Cover reverse completion order and resizing during search.
- Persistent failures leave editing disabled. Name failed sources and offer retry. Reverting the change requires no data migration.
