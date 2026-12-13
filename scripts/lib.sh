#!/usr/bin/env bash
# shellcheck disable=SC2018,SC2019 # tr with A-Z under LC_ALL=C
# Pure helper functions for dev.sh (sourced; tests: scripts/test/lib_test.sh).
# Run under bash 3.2 (macOS) and bash 5 (Linux).

# Semver vX.Y.Z (no pre-release, no leading zeros)
semver_ok() {
  local v part old="$IFS"
  case "$1" in v*) ;; *) return 1 ;; esac
  v="${1#v}"
  case "$v" in *.*.*.* | .* | *. | *..*) return 1 ;; esac
  IFS=.
  # shellcheck disable=SC2086 # splitting at the dot is intended
  set -- $v
  IFS="$old"
  [ "$#" = 3 ] || return 1
  for part in "$@"; do
    case "$part" in '' | *[!0-9]*) return 1 ;; esac
    case "$part" in 0) ;; 0*) return 1 ;; esac
  done
  return 0
}

# Is version $1 strictly newer than $2 (both vX.Y.Z)? An empty $2 (no tag yet) counts as older.
semver_newer() {
  local a="${1#v}" b="${2#v}" i x y
  [ -n "$2" ] || return 0
  for i in 1 2 3; do
    x="$(printf '%s' "$a" | cut -d. -f"$i")"
    y="$(printf '%s' "$b" | cut -d. -f"$i")"
    if [ "$x" -gt "$y" ]; then return 0; fi
    if [ "$x" -lt "$y" ]; then return 1; fi
  done
  return 1
}

# Highest version from a list of tags (one per line, on stdin); only valid vX.Y.Z count.
semver_highest() {
  local t best=""
  while IFS= read -r t; do
    semver_ok "$t" || continue
    if [ -z "$best" ] || semver_newer "$t" "$best"; then best="$t"; fi
  done
  printf '%s' "$best"
}

# Prints the section "## [X.Y.Z]" of a changelog file (without the heading, without blank lines at the edges).
# Returns 1 if the section is missing or empty.
changelog_section() {
  local version="${1#v}" file="$2" text
  [ -f "$file" ] || return 1
  text="$(awk -v v="$version" '
    /^## \[/ { if (on) exit; if (index($0, "## [" v "]") == 1) { on = 1; next } }
    on && /^\[[^]]+\]: / { next } # link references at the end of the file
    on { z[++n] = $0 }
    END { a = 1; while (a <= n && z[a] == "") a++; while (n >= a && z[n] == "") n--; for (i = a; i <= n; i++) print z[i] }
  ' "$file")"
  [ -n "$text" ] || return 1
  printf '%s\n' "$text"
}

# Prints the given Go files whose first line is not the license line (CLAUDE.md: every Go file starts with it).
files_without_spdx() {
  local f
  for f in "$@"; do
    [ "$(head -n 1 "$f")" = "// SPDX-License-Identifier: MIT" ] || printf '%s\n' "$f"
  done
}
