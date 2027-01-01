#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "Penggunaan: $0 <benchstat.csv>" >&2
  exit 2
fi

awk -F, '
/^,sec\/op,/ { metric = "sec/op"; next }
/^,B\/op,/ { metric = "B/op"; next }
/^,allocs\/op,/ { metric = "allocs/op"; next }
/^[[:space:]]*$/ { metric = ""; next }
/^,/ { next }
metric == "" || $1 == "geomean" { next }
{
  old_value = $2 + 0
  new_value = $4 + 0
  if (old_value <= 0 || new_value <= 0) {
    next
  }
  change = (new_value - old_value) / old_value
  if (change > 0.20) {
    printf "REGRESI %s pada %s: %.3f -> %.3f (+%.2f%%)\n", metric, $1, old_value, new_value, change * 100
    failed = 1
  }
}
END {
  if (failed) {
    exit 1
  }
  print "Tidak ada regresi benchmark lebih dari 20%."
}
' "$1"
