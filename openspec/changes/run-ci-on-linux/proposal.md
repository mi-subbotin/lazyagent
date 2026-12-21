## Today

```mermaid
flowchart LR
 A[PR or main push] -->|test and vuln| B[macos-14]
 B -->|unsupported runner| C[Cancelled before checkout]
```

## After

```mermaid
flowchart LR
 A[PR or main push] -->|test and vuln| B["ubuntu-slim (changed)"]
 B -.->|removed| C[Cancelled before checkout]
 B -->|same commands| D["Linux results (new)"]
```

## Names

| Identifier | Location | Type | Values | Default |
| --- | --- | --- | --- | --- |
| jobs.test.runs-on | .github/workflows/ci.yml | label | ubuntu-slim | previously macos-14 |
| jobs.vuln.runs-on | .github/workflows/ci.yml | label | ubuntu-slim | previously macos-14 |

## Why

Run 50717856578 was cancelled before checkout because the macOS runner configuration was unsupported. The owner requested the smallest GitHub-hosted Linux runner for tests.

## What Changes

- Run both jobs on single-core Linux and align contributor instructions. Preserve existing checks, triggers and permissions.

## Capabilities

### New Capabilities

- `linux-ci` — Linux checks for pull requests and main.

### Modified Capabilities

None.

## Impact

Red risk for .github/workflows/ci.yml and AGENTS.md. Acceptance requires Linux jobs to execute without a macOS test job. No changes to release publishing. Revert the workflow commit to roll back. The owner selected Linux only.
