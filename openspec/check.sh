#!/bin/sh
# Run from the repository root. OpenSpec validates specs, this checks the proposal structure.
set -eu
if [ "$#" -ne 1 ] || ! printf '%s\n' "$1" | grep -Eq '^[a-z][a-z0-9]*(-[a-z0-9]+)*$'; then
    echo "Usage: sh openspec/check.sh <change-id>" >&2
    exit 2
fi
dir="openspec/changes/$1"
for file in proposal.md design.md tasks.md; do
    test -s "$dir/$file" || { echo "Missing or empty $dir/$file" >&2; exit 1; }
done
awk '
    /^[[:space:]]*$/ { next }
    stage == 0 && /^# / { next }
    stage < 6 {
        if (stage == 0 && $0 == "## Today") stage++
        else if (stage == 3 && $0 == "## After") stage++
        else if ((stage == 1 || stage == 4) && $0 == "```mermaid") stage++
        else if (stage == 2 || stage == 5) {
            if ($0 == "```") {
                if (!body) exit 1
                body = 0
                stage++
            } else body++
        } else exit 1
    }
    END { if (stage != 6) exit 1 }
' "$dir/proposal.md" || {
    echo "Start proposal.md with ## Today and ## After, each followed by a nonempty mermaid fence. See WORKFLOW.md." >&2
    exit 1
}
openspec validate "$1" --strict
