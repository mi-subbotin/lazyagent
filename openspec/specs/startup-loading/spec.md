# startup-loading Specification

## Purpose

Make available items usable while other sources and library checks are still pending, without allowing changes based on incomplete information.

## Requirements

### Requirement: Progressive first view

The TUI SHALL display progress and allow browsing each successful source as it arrives, independently of source order and final checks.

#### Scenario: Slow first source
- **WHEN** the first configured source is blocked and a later source returns visible items
- **THEN** those items are searchable and inspectable before the blocked source finishes, progress shows responses versus total, and the user can quit

#### Scenario: Checks pending
- **WHEN** all sources have responded and metadata checks are still running
- **THEN** the tree remains navigable, the checking stage is visible and unverified classifications are withheld

#### Scenario: No data
- **WHEN** there are no enabled sources or every source succeeds with zero items
- **THEN** loading terminates with the normal empty view

### Requirement: Safe partial results

The TUI SHALL prevent user actions that modify managed items while startup results are incomplete or any source has failed.

#### Scenario: Attempted change
- **WHEN** a user attempts placement, editing, deletion or sync on incomplete data
- **THEN** no write is started and the interface explains why

#### Scenario: One failed source
- **WHEN** a source fails and another succeeds
- **THEN** the successful items remain available for browsing, the failed source is named and retry is offered

#### Scenario: All failed
- **WHEN** every source fails
- **THEN** progress ends with an error identifying the sources and the user can retry or quit

#### Scenario: Recovery
- **WHEN** a retry succeeds and checks finish
- **THEN** the warning clears and normally permitted actions are available again

### Requirement: Consistent results

The TUI SHALL preserve current navigation and produce the same final items, ordering, scope and metadata as a successful full load with the same inputs.

#### Scenario: Out-of-order completion
- **WHEN** later responses insert rows above a selected item that still matches the active filter
- **THEN** the filter and selected item remain stable and final results include correct library, drift, session, duplicate and usage information

#### Scenario: Superseded load
- **WHEN** an old result or check finishes after a new load starts
- **THEN** the old response cannot change the current tree, errors, progress or action availability

#### Scenario: Outside a project
- **WHEN** startup runs without a project in the default scope
- **THEN** no local items appear at any stage
