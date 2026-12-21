## Context
Both existing jobs were cancelled before execution on macos-14.
## Goals / Non-Goals
Run tests on Linux only. Keep tag workflows out of scope.
## Decisions
Use ubuntu-slim for both jobs per the owner's minimal runner request. Keep setup-go and race detection. No larger runner or matrix.
## Risks / Trade-offs
Cold dependency builds may be slower on one core. Review job logs before merge.

The first Linux run showed that govulncheck v1.11.0 requires Go 1.26 or later. After the owner requested a toolchain upgrade, use go.mod as the shared source for tests, scanning and release builds. Pin Go 1.27.5 without a redundant toolchain directive. Keep the same scanner and failure semantics.
