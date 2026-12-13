#!/usr/bin/env bash
# shellcheck disable=SC2016 # text in single quotes is intended
# Tests for scripts/release.sh: the version that Conventional Commits call for, the draft of the CHANGELOG section, what a
# release may do. The repository of the tests is a temporary one with a bare "remote" next to it, to see that nothing is pushed.
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/lib.sh
. "$here/../lib.sh"
# shellcheck source=scripts/release.sh
. "$here/../release.sh"
tmp="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/gdv-releasetest.XXXXXX")" && pwd)"
T_CLEANUP='rm -rf "$tmp"'
tab="$(printf '\t')"

# --- commits_parse: type, breaking, scope, description
parsed="$(printf '%s\n' 'feat(catalog): add field lookup' '' 'Refs #1' \
  | { cat; printf '\036'; printf '%s\n' 'fix: stop reading at a blank' ''; printf '\036'; \
      printf '%s\n' 'refactor(gdv)!: rename a thing' ''; printf '\036'; \
      printf '%s\n' 'docs: say it' '' 'BREAKING CHANGE: the docs changed' ''; printf '\036'; \
      printf '%s\n' 'Merged something odd' ''; printf '\036'; } | commits_parse)"
equal parse_count 5 "$(printf '%s\n' "$parsed" | grep -c .)"
equal parse_feat "feat${tab}0${tab}catalog${tab}add field lookup" "$(printf '%s\n' "$parsed" | sed -n 1p)"
equal parse_fix "fix${tab}0${tab}${tab}stop reading at a blank" "$(printf '%s\n' "$parsed" | sed -n 2p)"
equal parse_bang "refactor${tab}1${tab}gdv${tab}rename a thing" "$(printf '%s\n' "$parsed" | sed -n 3p)"
equal parse_footer "docs${tab}1${tab}${tab}say it" "$(printf '%s\n' "$parsed" | sed -n 4p)"
equal parse_other "other${tab}0${tab}${tab}Merged something odd" "$(printf '%s\n' "$parsed" | sed -n 5p)"
equal parse_none "" "$(printf '' | commits_parse)"

# --- release_level: the highest bump wins
level() { printf '%s\n' "$@" | release_level; }
equal level_none none "$(level "docs${tab}0${tab}${tab}x" "chore${tab}0${tab}${tab}y" "refactor${tab}0${tab}${tab}z")"
equal level_empty none "$(printf '' | release_level)"
equal level_fix patch "$(level "docs${tab}0${tab}${tab}x" "fix${tab}0${tab}${tab}y")"
equal level_perf patch "$(level "perf${tab}0${tab}${tab}x")"
equal level_feat minor "$(level "fix${tab}0${tab}${tab}y" "feat${tab}0${tab}${tab}x")"
equal level_feat_first minor "$(level "feat${tab}0${tab}${tab}x" "fix${tab}0${tab}${tab}y")"
equal level_breaking major "$(level "feat${tab}0${tab}${tab}x" "fix${tab}1${tab}${tab}y" "feat${tab}0${tab}${tab}z")"

# --- next_version
equal next_first v0.1.0 "$(next_version "" none)"
equal next_first_any v0.1.0 "$(next_version "" major)"
equal next_patch v0.1.1 "$(next_version v0.1.0 patch)"
equal next_minor v0.2.0 "$(next_version v0.1.4 minor)"
equal next_major_on_v0_is_minor v0.2.0 "$(next_version v0.1.4 major)"
equal next_major_from_v1 v2.0.0 "$(next_version v1.4.2 major)"
equal next_minor_from_v1 v1.5.0 "$(next_version v1.4.2 minor)"
equal next_patch_from_v1 v1.4.3 "$(next_version v1.4.2 patch)"
equal next_two_digits v0.10.0 "$(next_version v0.9.3 minor)"
fails next_none next_version v0.1.0 none
succeeds match_same version_matches v0.2.0 v0.2.0
fails match_other version_matches v0.3.0 v0.2.0

# --- changelog_draft
draft="$(printf '%s\n' "feat${tab}0${tab}catalog${tab}add Kind.String" "fix${tab}0${tab}${tab}read a blank sign" \
  "refactor${tab}1${tab}gdv${tab}make Decimal signed" "perf${tab}0${tab}${tab}speed up Choose" "docs${tab}0${tab}${tab}write README" \
  "test${tab}0${tab}${tab}cover it" | changelog_draft v0.2.0 2026-12-13)"
contains draft_heading "$draft" "## [0.2.0] - 2026-12-13"
contains draft_breaking "$draft" "### Changed — Breaking (v0.x)

- gdv: make Decimal signed"
contains draft_added "$draft" "### Added

- catalog: add Kind.String"
contains draft_fixed "$draft" "### Fixed

- read a blank sign"
contains draft_changed "$draft" "### Changed

- speed up Choose"
case "$draft" in *"write README"* | *"cover it"*) fail "draft_docs: docs and tests are not listed" ;; *) ok ;; esac
major="$(printf '%s\n' "feat${tab}1${tab}${tab}drop it" | changelog_draft v2.0.0 2026-12-13)"
contains draft_breaking_v2 "$major" "### Changed — Breaking
"
case "$major" in *"(v0.x)"*) fail "draft_v2: v0.x named in v2" ;; *) ok ;; esac
only_fix="$(printf '%s\n' "fix${tab}0${tab}${tab}x" | changelog_draft v0.1.1 2026-12-13)"
case "$only_fix" in *"### Added"* | *"### Changed"*) fail "draft_empty_groups: empty groups are left out" ;; *) ok ;; esac

# --- release_requirements: each condition red on its own
cl="$tmp/CHANGELOG.md"
printf '# Changelog\n\n## [Unreleased]\n\n## [0.2.0] - 2026-01-01\n\n- Old\n' >"$cl"
fails rel_no_section release_requirements v0.3.0 "$cl" v0.2.0 main 1
printf '\n## [0.3.0] - 2026-02-01\n\n- x\n' >>"$cl"
succeeds rel_good release_requirements v0.3.0 "$cl" v0.2.0 main 1
fails rel_old release_requirements v0.2.0 "$cl" v0.2.0 main 1
fails rel_branch release_requirements v0.3.0 "$cl" v0.2.0 develop 1
fails rel_dirty release_requirements v0.3.0 "$cl" v0.2.0 main 0
fails rel_semver release_requirements 0.3.0 "$cl" v0.2.0 main 1
message="$(release_requirements v0.3.0 "$cl" v0.2.0 develop 0 || true)"
contains rel_message1 "$message" "on main only"
contains rel_message2 "$message" "uncommitted"

# --- changelog_insert: above the newest released section, below Unreleased; never twice
printf '## [0.9.0] - 2026-12-13\n\n### Added\n\n- new\n' >"$tmp/draft.md"
printf '# Changelog\n\n## [Unreleased]\n\n## [0.2.0] - 2026-01-01\n\n- Old\n' >"$cl"
changelog_insert "$cl" "$tmp/draft.md"
equal insert_order "# Changelog

## [Unreleased]

## [0.9.0] - 2026-12-13

### Added

- new

## [0.2.0] - 2026-01-01

- Old" "$(cat "$cl")"
before="$(cat "$cl")"
fails insert_twice changelog_insert "$cl" "$tmp/draft.md"
equal insert_twice_unchanged "$before" "$(cat "$cl")"
printf '# Changelog\n' >"$tmp/short.md"
changelog_insert "$tmp/short.md" "$tmp/draft.md"
contains insert_at_end "$(cat "$tmp/short.md")" "## [0.9.0] - 2026-12-13"
fails insert_no_heading changelog_insert "$cl" "$tmp/short.md"

# --- ./dev.sh release in a temporary repository with a remote that must stay untouched
repo="$tmp/repo"
git init -q --bare "$tmp/remote.git"
git init -q -b main "$repo"
cd "$repo"
git config user.email t@example.invalid
git config user.name Test
git remote add origin "$tmp/remote.git"
ROOT="$repo"
command_check() { return "${FAKE_CHECK_RC:-0}"; }
begin_heavy() { echo heavy >>"$tmp/heavy.log"; return "${FAKE_LOCK_RC:-0}"; }
commit() { printf '%s\n' "$1" >>file.txt; git add file.txt; git commit -q -m "$1"; }
release() { command_release "$@" 2>&1; }
printf '# Changelog\n\n## [Unreleased]\n' >CHANGELOG.md
git add CHANGELOG.md
commit "feat(a): first thing"
commit "docs: say it"

out="$(release)"
contains first_version "$out" "v0.1.0"
contains first_draft "$out" "## [0.1.0]"
equal first_changes_nothing "" "$(git status --porcelain)"
out="$(release v0.2.0 || true)"
contains mismatch_refused "$out" "does not match"
fails mismatch_exit command_release v0.2.0
out="$(release v1.0.0)"
contains first_v1 "$out" "## [1.0.0]"

# --draft writes into CHANGELOG.md and nothing else
release --draft --dry-run >/dev/null
equal draft_dry_run_unchanged "# Changelog

## [Unreleased]" "$(cat CHANGELOG.md)"
release v0.1.0 --draft >/dev/null
contains draft_written "$(cat CHANGELOG.md)" "## [0.1.0] - "
git add CHANGELOG.md
git commit -q -m "docs: add the changelog of v0.1.0"

# --tag --dry-run changes nothing, --tag tags locally, a red check does not tag, nothing reaches the remote
out="$(release --tag --dry-run)"
contains tag_dry_run "$out" "[dry-run]   git tag -a v0.1.0"
equal tag_dry_run_no_tag "" "$(git tag --list)"
FAKE_CHECK_RC=1 release --tag >/dev/null || true
equal tag_red_check "" "$(git tag --list)"
out="$(release --tag)"
equal tag_made v0.1.0 "$(git tag --list)"
contains tag_not_pushed "$out" "Nothing was pushed"
equal remote_has_no_tag "" "$(git --git-dir="$tmp/remote.git" tag --list)"
equal remote_has_no_branch "" "$(git --git-dir="$tmp/remote.git" branch --list)"
fails tag_twice command_release v0.1.0 --tag

# after the tag: a docs commit asks for no release, a fix for a patch, a breaking change for a minor (v0.x)
commit "docs: more words"
out="$(release || true)"
contains nothing_due "$out" "No release is due"
fails nothing_due_exit command_release
commit "fix(a): a blank"
contains patch_due "$(release)" "v0.1.1"
commit "feat(a)!: break it"
contains breaking_on_v0_is_minor "$(release)" "v0.2.0"
contains breaking_in_draft "$(release)" "### Changed — Breaking (v0.x)"

# --draft, also with --dry-run, fails the same way when the section exists
fails draft_exists command_release v0.1.0 --draft
fails draft_exists_dry_run command_release v0.1.0 --draft --dry-run
# --tag takes the lock of the heavy runs before check, and a taken lock stops it
: >"$tmp/heavy.log"
printf '## [0.2.0] - 2026-12-13\n\n- x\n' >"$tmp/s.md"
changelog_insert CHANGELOG.md "$tmp/s.md"
git add CHANGELOG.md; git commit -q -m "docs: changelog of v0.2.0"
FAKE_LOCK_RC=1 release --tag >/dev/null || true
equal tag_lock_taken v0.1.0 "$(git tag --list)"
equal tag_asks_for_lock heavy "$(head -1 "$tmp/heavy.log")"
release --tag >/dev/null
equal tag_with_lock "v0.1.0
v0.2.0" "$(git tag --list)"
git tag -d v0.2.0 >/dev/null

# requirements of --tag: a dirty tree and another branch stop it
printf 'x\n' >>file.txt
fails dirty_tree command_release --tag
git checkout -q -- file.txt
git checkout -q -b other
fails other_branch command_release --tag
git checkout -q main
git reset -q --hard HEAD~1 # the changelog of v0.2.0 is gone again
fails tag_without_section command_release --tag
cd "$tmp"
