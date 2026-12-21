## Today

```mermaid
flowchart LR
 A["v* tag"] -->|release job| B["macos-14"]
 B -->|unsupported| C["Job cancelled"]
```

## After

```mermaid
flowchart LR
 A["v* tag"] -->|release job| B["ubuntu-slim (changed)"]
 B -.->|removed| C["Job cancelled"]
 B -->|GoReleaser| D["macOS arm64 and amd64 archives"]
 D -->|publish| E["GitHub Release and Homebrew"]
```

## Names

| Identifier | Location | Type | Values | Default |
| --- | --- | --- | --- | --- |
| jobs.release.runs-on | .github/workflows/release.yml | runner | ubuntu-slim | macos-14 |
| release tag | Git | version | v0.7.0 | previous v0.6.1 |

## Why

The owner selected v0.7.0 for progressive startup and the dependency fixes since v0.6.1. GitHub rejected macos-14 before checkout in run 50717856578.

## What Changes

- Replace the release runner. Keep tag triggers, permissions, secret references, Go version source, Homebrew destination and both Darwin targets unchanged.
- Publish a single minor release from the verified main commit after merge.

## Capabilities

### New Capabilities

- `release-publishing` covers the existing release outputs and Linux runner.

### Modified Capabilities

None.

## Impact

Red risk for .github/workflows/release.yml. Accept when the release runner is Linux, both archives match the published checksums and the formula points to the release. No publishing on PR events. Revert the workflow change before tagging if needed. After publication, fix forward without moving the tag.
