#!/usr/bin/env bash
set -uo pipefail

title="$1"
shift
log="$(mktemp)"
"$@" 2>&1 | tee "$log"
code="${PIPESTATUS[0]}"

if [ "$code" -ne 0 ]; then
  relevant="$(sed -e 's/\x1b\[[0-9;]*m//g' "$log" | grep -vE '^(ok|\?)[[:space:]]|\[no test files\]|^PASS' | tail -n 200)"
  {
    printf '### %s failed\n\n```text\n' "$title"
    printf '%s\n' "$relevant"
    printf '```\n'
  } >>"${GITHUB_STEP_SUMMARY:-/dev/stdout}"
  first="$(printf '%s\n' "$relevant" | grep -m1 -E '^[[:space:]]*--- FAIL|^panic:|Error:|^FAIL' || printf 'see the job summary')"
  printf '::error title=%s::%s\n' "$title" "$first"
fi
rm -f "$log"
exit "$code"
