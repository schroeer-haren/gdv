#!/usr/bin/env bash
# Coverage report from the profile of `go test -coverprofile` (sourced by dev.sh; test: scripts/test/cover_test.sh).

# cover_threshold <package-path-without-module> <threshold-file>: percent that applies to the package (first matching line)
cover_threshold() {
  local pkg="$1" file="$2" pattern percent rest
  while read -r pattern percent rest; do
    case "$pattern" in '' | '#'*) continue ;; esac
    # shellcheck disable=SC2254 # the pattern from the file is meant as a glob
    case "$pkg" in $pattern) echo "$percent"; return 0 ;; esac
  done <"$file"
  echo 90
}

# cover_report <profile> <threshold-file> <module>: table per package from a profile of `go test -coverprofile`
# (statements with a count > 0 are covered; packages without tests are in the profile with 0). The text output of
# `go test -cover` is no use for this: with packages without tests the lines run together. Returns 1 if a package is below
# its threshold (an empty profile is green).
cover_report() {
  local profile="$1" thresholds="$2" module="$3" pkg total covered pct want status rc=0 rows=0
  printf '%-44s %10s %9s  %s\n' Package Coverage Threshold Result
  printf '%-44s %10s %9s  %s\n' '--------------------------------------------' '----------' '---------' '---------'
  while read -r pkg total covered; do
    [ -n "$pkg" ] || continue
    pkg="${pkg#"$module"}"; pkg="${pkg#/}"; [ -n "$pkg" ] || pkg=.
    rows=$((rows + 1))
    if [ "$total" = 0 ]; then
      printf '%-44s %10s %9s  %s\n' "$pkg" - - 'no statements'
      continue
    fi
    want="$(cover_threshold "$pkg" "$thresholds")"
    pct="$(awk -v g="$covered" -v t="$total" 'BEGIN { printf "%.1f", g * 100 / t }')"
    if awk -v g="$covered" -v t="$total" -v s="$want" 'BEGIN { exit !(g * 100 >= s * t) }'; then status=ok; else status='TOO LOW'; rc=1; fi
    printf '%-44s %9s%% %8s%%  %s\n' "$pkg" "$pct" "$want" "$status"
  done < <(awk '
    NR == 1 && /^mode:/ { next }
    {
      n = split($1, t, ":"); file = t[1]
      sub(/\/[^\/]*$/, "", file)
      total[file] += $2
      if ($3 > 0) covered[file] += $2
      known[file] = 1
    }
    END { for (d in known) print d, total[d] + 0, covered[d] + 0 }
  ' "$profile" | LC_ALL=C sort)
  # empty profile: the module has no statements yet (a test failure is already red in the test step)
  if [ "$rows" = 0 ]; then echo "No statements in the module - nothing to rate."; fi
  return "$rc"
}
