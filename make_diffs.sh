#!/usr/bin/env bash
# Helper script to generate unified diffs between consecutive tutorial steps.

set -euo pipefail

mkdir -p diff

diff_pair() {
  local prev="$1"
  local next="$2"
  local out="$3"
  # diff exits 1 when files differ, 0 when identical, and >1 on error.
  local status=0
  diff -u "$prev" "$next" > "$out" || status=$?
  if [ "$status" -gt 1 ]; then
    return "$status"
  fi
}

diff_pair main.go        step01/main.go diff/01.go
diff_pair step01/main.go step02/main.go diff/12.go
diff_pair step02/main.go step03/main.go diff/23.go
diff_pair step03/main.go step04/main.go diff/34.go
diff_pair step04/main.go step05/main.go diff/45.go
diff_pair step05/main.go step06/main.go diff/56.go
diff_pair step06/main.go step07/main.go diff/67.go
diff_pair step07/main.go step08/main.go diff/78.go
diff_pair step08/main.go step09/main.go diff/89.go
diff_pair step09/main.go step10/main.go diff/910.go
