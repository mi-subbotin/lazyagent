## Today

```mermaid
flowchart TD
    A["Model.Init"] -->|loadCmd| B["Source.List in sequence"]
    B -->|all items| C["Library, session, duplicate and usage checks"]
    C -->|itemsLoadedMsg| D["Model.Update"]
    D -->|first tree| E["Model.View"]
    B -->|abort on first error| D
```

## After

```mermaid
flowchart TD
    A["Model.Init (changed)"] -->|independent commands| B["Source.List (changed)"]
    B -->|sourceLoadedMsg| D["Model.Update (changed)"]
    D -->|first items and progress| E["Model.View (changed)"]
    D -->|all results in configured order| C["Library, session, duplicate and usage checks"]
    C -->|itemsLoadedMsg| D
    B -.->|removed abort on first error| D
```

## Names

| Identifier | Location | Type | Values | Default |
|---|---|---|---|---|
| Model.Init, Model.loadCmd | internal/tui/app.go | methods | startup and reload commands | Init starts load |
| Source.List | internal/sources/source.go | method | items and error | configured sources |
| sourceLoadedMsg (new) | internal/tui/app.go | message | generation, source index, items, error | one per source |
| Model.loadGeneration (new) | internal/tui/app.go | uint64 | monotonically increasing | 0 |
| Model.loading | internal/tui/app.go | bool | pending work | true |
| itemsLoadedMsg | internal/tui/app.go | message | final items, error, new generation field | empty |
| Model.Update, Model.View | internal/tui/app.go | methods | receive messages, render state | loading screen |

## Why

The startup screen hides usable items until every source and metadata check finishes. A slow adapter delays the entire tree.

## What Changes

- Show progress and publish items as each source finishes. Allow navigation, search, inspection and exit.
- Run common checks once in the background after the last successful response. Withhold unverified badges and prevent writes while data is incomplete.
- Identify failed sources and retain successful results. Press `r` to retry.

## Capabilities

### New Capabilities

- `startup-loading` covers progressive loading of the TUI tree.

### Modified Capabilities

None.

## Impact

Yellow risk. Changes affect the TUI, test harness and architecture documentation. File formats, CLI options, project indexing, adapter selection and persistent cache formats stay unchanged. Revert the startup commit to restore the previous loading flow. No migration is required.

**Acceptance criteria.** A blocked source or delayed metadata check must leave fast results searchable and allow quitting. Final order and badges must match a full scan. Stale responses must never overwrite current results.

**Owner decision.** Allow read-only access to partial results. Keep writes disabled after a source failure until a successful retry. Subsequent reloads may also use progressive loading.
