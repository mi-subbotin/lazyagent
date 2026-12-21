# release-publishing Specification

## Purpose

Publish the macOS CLI and Homebrew formula from a verified version tag.

## Requirements

### Requirement: Versioned release
The release job SHALL run on ubuntu-slim for version tags and preserve both macOS targets.

#### Scenario: Release tag
- **WHEN** the owner authorizes v0.7.0 and the tag is pushed on verified main
- **THEN** GitHub publishes arm64 and amd64 Darwin archives with checksums and the tap receives the matching formula

#### Scenario: Pull request
- **WHEN** a branch or pull request is updated without a version tag
- **THEN** the release job does not publish anything
