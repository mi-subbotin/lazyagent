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
 B -->|Go from go.mod| D["Linux tests (new)"]
 B -->|Go from go.mod| E["govulncheck (changed)"]
```

## Names

| Identifier | Location | Type | Values | Default |
| --- | --- | --- | --- | --- |
| jobs.test.runs-on | .github/workflows/ci.yml | label | ubuntu-slim | previously macos-14 |
| jobs.vuln.runs-on | .github/workflows/ci.yml | label | ubuntu-slim | previously macos-14 |
| go | go.mod | Go version | 1.27.5 | previously 1.25.0 |
| go-version-file | CI and release setup-go steps | path | go.mod | previously separate versions |
| golang.org/x/text | go.mod | module | v0.39.0 | v0.30.0 |
| github.com/yuin/goldmark | go.mod | module | v1.7.17 | v1.7.13 |
| golang.org/x/mod | go.mod | module | v0.37.0 | v0.35.0 |

## Why

Run 50717856578 was cancelled before checkout because the macOS runner configuration was unsupported. The owner requested the smallest GitHub-hosted Linux runner for tests.

## What Changes

- Run both jobs on single-core Linux and align contributor instructions. Resolve the two reachable findings from the first successful scanner installation. Preserve existing checks, triggers and permissions.

## Capabilities

### New Capabilities

- `linux-ci` — Linux checks for pull requests and main.

### Modified Capabilities

None.

## Impact

Red risk for .github/workflows/ci.yml and AGENTS.md. Acceptance requires Linux jobs to execute without a macOS test job. Also review .github/workflows/release.yml for the version input only. No changes to release publishing. Revert the workflow commit to roll back. The owner selected Linux only.
