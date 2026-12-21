## Context

A pushed version tag runs GoReleaser and publishes to GitHub and the Homebrew tap.

## Goals / Non-Goals

Unblock v0.7.0 without changing artifact formats or adding Linux binaries.

## Decisions

Use the existing Linux CI runner type. GoReleaser already cross-compiles with CGO_ENABLED=0. Keep the release job isolated from pull request code. Use a single minor bump to include both the feature and the security fixes.

## Risks / Trade-offs

A successful PR build cannot prove tag-only publishing credentials work. Check the workflow, both checksums and the formula after tagging. If publication partially succeeds, inspect existing assets before any retry.
