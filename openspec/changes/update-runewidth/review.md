## Verdict
Yellow risk. Ready for Linux checks. This supersedes the proposed dependency version in #11. Keep it separate from v0.7.0. Target v0.7.1 if this is the next patch.

## Questions for the owner
None.

## Checked
Reviewed go.mod and go.sum. Only go-runewidth changed. Module verification and strict OpenSpec validation passed. TestPadRightWUnicode and TestTruncRunes cover wide text, emoji, joined emoji and combining marks. These tests use explicit expected values. No tests were removed. No file operations, external inputs or permissions changed. Linux CI verifies the suite. Physical terminal font rendering is outside this dependency change. Revert this commit to restore v0.0.19.
