## Verdict

Yellow. Local review found no remaining blocker in the startup flow. Ready for owner review after the Linux runner change. The proposed After diagram applies.

## Questions for the owner

None. If an adapter ignores cancellation, its replacement waits for the previous call to return. Source failures intentionally leave the result read-only.

## Checked

- Progressive first view — TestStartupProgress reproduced the waiting bug before the change. TestStartupProgressAndChecks holds completion while navigating, filtering and resizing. TestStartupScopesAndEmpty covers empty sources, mock mode and additional projects.
- Safe partial results — the harness rejects write commands before checks finish. TestStartupFailureRetry covers partial failure, total failure and recovery. A pseudo-terminal with a temporary home confirmed early browsing, no deletion and clean exit while a source was still pending.
- Consistency — TestStartupMetadataAndIsolation checks duplicate grouping and snapshot ownership. TestStartupSuperseded covers stale source and final replies. Reviewed the shared enrichment path for drift, session and usage parity.
- Local security review — writes are gated by a read-only input handler. Adapter locks prevent overlapping reads of the same source. The checks lock serializes usage cache updates. No new data format or external endpoint.
- Existing tests — the harness drains batches and enrichment follow-ups. Session date fixtures use calendar days because subtracting an hour crossed midnight. An attempt to reset HOME inside the harness hid caller-provided doctor fixtures and was removed. No tests deleted.
- Verification — build, vet, race suite and OpenSpec passed before the last guard refinements. Use GitHub Linux results for the final commit.

### Reproduction and timing

A temporary build overlay delayed the first adapter by 400 ms and the common checks by 200 ms. A pseudo-terminal launched the CLI with indexing and update checks disabled, one global Codex skill, and a fresh home reused for a second run. Measurements below are milliseconds from process launch to Init, the first View with items and final readiness. They measure model availability before terminal frame scheduling.

| Run | Init | First tree | Ready |
| --- | ---: | ---: | ---: |
| Before, fresh | 13.8 | 620.0 | 619.8 |
| Before, reused | 36.3 | 648.2 | 647.8 |
| After, fresh | 16.3 | 16.7 | 621.1 |
| After, reused | 36.1 | 36.8 | 640.6 |

Source completion took about 402–406 ms after Init and enrichment another 202–206 ms. Separate first executions of freshly built binaries took up to 528 ms before Init. The change reduces waiting after Init. It does not address process launch or guarantee a faster full scan on real data.

Rollback by reverting the startup commit. No data migration is required.

[GitHub Actions run 50719931418](https://github.com/mi-subbotin/lazyagent/actions/runs/50719931418) passed both jobs on ubuntu-slim with Go 1.27.5. [Vet, build and race tests](https://github.com/mi-subbotin/lazyagent/actions/runs/50719931418/job/156509567920) succeeded and govulncheck reported zero affected code paths. The controlled fixture exercises delayed commands independently of the GitHub runner.

## Published in v0.7.0

[Release v0.7.0](https://github.com/mi-subbotin/lazyagent/releases/tag/v0.7.0) includes the dependency fixes and progressive startup in a single minor release from b3c5352. [Main CI](https://github.com/mi-subbotin/lazyagent/actions/runs/50723343334) and [publication](https://github.com/mi-subbotin/lazyagent/actions/runs/50723964625) succeeded. Verified both macOS archive checksums against the release manifest and Homebrew formula.
