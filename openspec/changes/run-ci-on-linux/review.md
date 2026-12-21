## Verdict
Ready for owner review pending GitHub results. Red paths are .github/workflows/ci.yml and AGENTS.md.

## Questions for the owner
None. The separate release workflow still uses macos-14 and needs its own decision before the next tag.

## Checked
The prior runner failed before checkout. Reviewed both jobs and confirmed identical commands, triggers and permissions. No tests removed. OpenSpec and diff checks passed. GitHub checks on the PR are the integration test for runner selection. Revert the commit to roll back.
