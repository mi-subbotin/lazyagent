## Summary

<!-- One or two sentences: what does this PR change and why? -->

## OpenSpec change

<!-- Link proposal.md (Today and After), delta specs, review.md and any public issue. -->

## Release version

<!-- For every fix or feature, give the previous tag, proposed tag and reason. For other changes, explain why no release is needed. After merge, link the published release or record the pending step. -->

## Checklist

- [ ] Release version checked against current tags and the [release policy](https://github.com/mi-subbotin/lazyagent/blob/main/WORKFLOW.md#release-versioning)

- [ ] This task used its own Git worktree and branch
- [ ] Approved scope matches the diff and `sh openspec/check.sh <change-id>` passes
- [ ] Local review completed and verification evidence recorded in review.md
- [ ] `go build ./...` passes locally
- [ ] Tests added or updated (or rationale why none are needed)
- [ ] `go vet ./...` is clean
- [ ] `go test ./... -race -count=1` passes locally
- [ ] User-visible changes are documented (`README.md`, key bindings, help text)
- [ ] Breaking changes called out in the PR title and body
- [ ] If touching the shared store / projection logic, verify projections and recovery in an isolated temporary home

## Screenshots / recordings

<!-- For UI / TUI changes, paste a screenshot or asciinema link. Skip for backend-only changes. -->
