## Verdict

Ready for GitHub checks. The owner authorized merging this PR alone after green CI and publishing v0.7.0. Red path is .github/workflows/release.yml.

## Questions for the owner

None. The previous published release is v0.6.1. The target v0.7.0 includes progressive startup and dependency security fixes.

## Checked

The release workflow diff changes one runner label. Reviewed the tag-only trigger, contents permission, secret references, GoReleaser hooks and CGO-disabled targets. No credentials, tests or publishing destinations changed. The release workflow itself runs only on the authorized tag. Verify the resulting archives, checksums and Homebrew formula. Revert before tagging if CI indicates a blocker.
