## Context
The TUI uses StringWidth for padding and a combination of StringWidth and RuneWidth for clipping.

## Goals / Non-Goals
Verify display-cell budgets with the newer dependency. Keep line wrapping and other rendering logic unchanged.

## Decisions
Use the existing helper tests with explicit expected strings. The module graph already includes uax29/v2 above the minimum required by go-runewidth.

## Risks / Trade-offs
Terminal font and width settings can vary. Test the standard Linux runner and avoid deriving expectations from the library being verified.
