#!/usr/bin/env bash
# shellcheck disable=SC2016 # text in single quotes is intended
# Tests for scripts/lib.sh: semver, changelog, release requirements.
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/lib.sh
. "$here/../lib.sh"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/gdv-libtest.XXXXXX")"
T_CLEANUP='rm -rf "$tmp"'

# --- semver
for v in v0.0.1 v1.2.3 v10.20.30; do succeeds "semver-ok $v" semver_ok "$v"; done
for v in 1.2.3 v1.2 v1.2.3.4 v01.2.3 v1.2.x v1.2.3-rc.1 v1..3 v1.2.3. "" v; do fails "semver-bad $v" semver_ok "$v"; done
succeeds newer1 semver_newer v0.2.0 v0.1.9
succeeds newer2 semver_newer v1.0.0 v0.99.99
succeeds newer3 semver_newer v0.10.0 v0.9.0
succeeds newer4 semver_newer v0.0.1 ""
fails newer5 semver_newer v1.0.0 v1.0.0
fails newer6 semver_newer v0.9.0 v0.10.0
equal highest v0.10.0 "$(printf 'v0.9.0\nlatest\nv0.10.0\nv0.2.0\n' | semver_highest)"
equal highest_leer "" "$(printf '' | semver_highest)"

# --- changelog_section
cl="$tmp/CHANGELOG.md"
cat >"$cl" <<'EOC'
# Changelog

## [Unreleased]

### Added

- Something new

## [0.2.0] - 2026-01-02

### Fixed

- Fix A
- Fix B

## [0.1.0] - 2026-01-01

- First

## [0.0.9] - 2025-12-31

EOC
equal cl1 "### Fixed

- Fix A
- Fix B" "$(changelog_section v0.2.0 "$cl")"
equal cl2 "- First" "$(changelog_section v0.1.0 "$cl")"
fails cl3 changelog_section v0.3.0 "$cl"
fails cl4 changelog_section v0.0.9 "$cl"
fails cl5 changelog_section v0.2.0 "$tmp/missing.md"
fails cl6 changelog_section v0.2 "$cl"
# link references at the end of the file are no part of the last section
printf '\n[Unreleased]: https://example.invalid/compare\n[0.0.9]: https://example.invalid/tag\n' >>"$cl"
fails cl7 changelog_section v0.0.9 "$cl"
printf '## [0.5.0] - 2026-03-01\n\n- Last\n\n[0.5.0]: https://example.invalid/tag\n' >"$tmp/cl2.md"
equal cl8 "- Last" "$(changelog_section v0.5.0 "$tmp/cl2.md")"

# --- files_without_spdx: every Go file starts with the license line
printf '%s\n' '// SPDX-License-Identifier: MIT' '' 'package a' >"$tmp/good.go"
printf '%s\n' '// Package b.' 'package b' >"$tmp/missing.go"
printf '%s\n' '' '// SPDX-License-Identifier: MIT' 'package c' >"$tmp/second_line.go"
printf '%s\n' '// SPDX-License-Identifier: Apache-2.0' 'package d' >"$tmp/other.go"
: >"$tmp/empty.go"
equal spdx1 "" "$(files_without_spdx "$tmp/good.go")"
equal spdx2 "$tmp/missing.go" "$(files_without_spdx "$tmp/good.go" "$tmp/missing.go")"
equal spdx3 "$tmp/second_line.go" "$(files_without_spdx "$tmp/second_line.go")"
equal spdx4 "$tmp/other.go" "$(files_without_spdx "$tmp/other.go")"
equal spdx5 "$tmp/empty.go" "$(files_without_spdx "$tmp/empty.go")"
