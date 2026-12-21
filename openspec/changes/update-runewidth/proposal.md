## Today

```mermaid
flowchart LR
 A[Tree labels] -->|measure cells| B["go-runewidth v0.0.19"]
 B -->|width| C[Padding and truncation]
```

## After

```mermaid
flowchart LR
 A[Tree labels] -->|measure cells| B["go-runewidth v0.0.33 (changed)"]
 B -->|width| C[Padding and truncation]
 C -->|verify alignment| D["Unicode regression cases (new)"]
```

## Names

| Identifier | Location | Type | Values | Default |
| --- | --- | --- | --- | --- |
| github.com/mattn/go-runewidth | go.mod | dependency | v0.0.33 | v0.0.19 |
| padRightW, truncRunes | internal/tui/app.go | functions | text and cell budget | supplied by caller |

## Why

PR #11 targets an older version. The owner requested v0.0.33 and alignment coverage separately from v0.7.0.

## What Changes

- Update the direct dependency and checksums. Verify alignment of wide text and emoji, including joined sequences.

## Capabilities

### New Capabilities

- `terminal-width` specifies existing label alignment for the first time.

### Modified Capabilities

None.

## Impact

Yellow risk. No CLI, storage or renderer redesign. Accept when Linux checks and alignment cases pass. Revert the dependency update to roll back. This maintenance change targets the next patch release after v0.7.0, provisionally v0.7.1. Recheck tags before merge.
