# linux-ci Specification

## Purpose
Ensure repository checks execute on the smallest hosted Linux runner.

## Requirements

### Requirement: Linux jobs
CI SHALL run test and vulnerability checks on ubuntu-slim without macOS test jobs.

#### Scenario: PR or push targeting main
- **WHEN** a pull request targets main or a push updates main
- **THEN** both jobs use Linux and retain vet, build, race tests and govulncheck

#### Scenario: Toolchain selection
- **WHEN** CI or a release sets up Go
- **THEN** it uses the version in go.mod, initially 1.27.5
