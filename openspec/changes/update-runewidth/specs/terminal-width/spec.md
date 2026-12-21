## Purpose
Keep tree labels aligned across different character widths in a terminal.

## ADDED Requirements

### Requirement: Unicode alignment
The TUI SHALL pad labels to the specified number of terminal cells using the default Linux width settings.

#### Scenario: Wide text and emoji
- **WHEN** a two-cell wide character or joined emoji is padded to four cells
- **THEN** two spaces follow the original text

#### Scenario: Truncating a wide label
- **WHEN** a two-cell emoji followed by two ASCII characters must fit in three cells
- **THEN** the result contains the emoji and an ellipsis
