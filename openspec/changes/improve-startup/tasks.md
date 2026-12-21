## 1. Baseline and regression

- [x] 1.1 Measure process start to TUI, first usable item and full readiness on identical cold and warm fixtures in a temporary home. Record source and enrichment timings separately.
- [x] 1.2 Reproduce Slow first source and Checks pending with channel-controlled test doubles. Assert visibility before release of the blocked step without sleep-based timing.
- [x] 1.3 Audit shared adapter and usage caches for concurrent access and verify cancellation boundaries.

## 2. Progressive first view

- [x] 2.1 Dispatch per-source commands, collect ordered slots and report progress, including No data. Preserve allLocal and project scope.
- [x] 2.2 Render partial trees and restore selection, expansion and filter. Run final enrichment once on independently owned data.
- [x] 2.3 Handle One failed source, All failed and Recovery. Gate writes during partial results and show status and retry.
- [x] 2.4 Invalidate superseded loads across all reload entry points and ignore stale results. Preserve normal reload behavior.

## 3. Verification

- [x] 3.1 Unit tests for empty responses, out-of-order completion, stale messages, write guards and failure recovery.
- [x] 3.2 Functional tests in the TUI harness for batched commands, navigation, resize, search, retry and final metadata parity. Cover Outside a project, mock and allLocal.
- [x] 3.3 End-to-end terminal run with isolated fixtures and controlled slow source. Confirm early browsing, blocked writes, quit and final readiness. Repeat baseline measurements and report both timings.
- [x] 3.4 Update ARCHITECTURE.md and user-facing loading guidance. Run go vet, build, race tests and the OpenSpec check.
- [x] 3.5 Review the diff locally for races, cache integrity and write safety. Record scenario evidence, risks and rollback in review.md. Verify GitHub CI before owner merge.
