## Context
Both existing jobs were cancelled before execution on macos-14.
## Goals / Non-Goals
Run tests on Linux only. Keep tag workflows out of scope.
## Decisions
Use ubuntu-slim for both jobs per the owner's minimal runner request. Keep setup-go and race detection. No larger runner or matrix.
## Risks / Trade-offs
Cold dependency builds may be slower on one core. Review job logs before merge.
