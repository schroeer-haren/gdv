#!/usr/bin/env bash
# dev.sh - entry point for development and check runs of the GDV library. `./dev.sh help` lists all commands.
# Runs under bash 3.2 (macOS) and bash 5 (Linux). Tool versions: scripts/tools.env.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
cd "$ROOT"

# shellcheck source=/dev/null
. "$ROOT/scripts/tools.env"
# shellcheck source=scripts/lib.sh
. "$ROOT/scripts/lib.sh"
# shellcheck source=scripts/install.sh
. "$ROOT/scripts/install.sh"
# shellcheck source=scripts/catalog.sh
. "$ROOT/scripts/catalog.sh"
# shellcheck source=scripts/names.sh
. "$ROOT/scripts/names.sh"
# shellcheck source=scripts/sources-gen.sh
. "$ROOT/scripts/sources-gen.sh"
# shellcheck source=scripts/cover.sh
. "$ROOT/scripts/cover.sh"
# shellcheck source=scripts/publiccheck.sh
. "$ROOT/scripts/publiccheck.sh"
# shellcheck source=scripts/doctests.sh
. "$ROOT/scripts/doctests.sh"
# shellcheck source=scripts/release.sh
. "$ROOT/scripts/release.sh"
# shellcheck source=scripts/xport.sh
. "$ROOT/scripts/xport.sh"
# shellcheck source=scripts/lock.sh
. "$ROOT/scripts/lock.sh"

MODULE="$(awk '$1 == "module" { print $2; exit }' "$ROOT/go.mod")"
GDV_TOOLS="${GDV_TOOLS:-$HOME/.local/gdv-tools}"
export GDV_DATA="${GDV_DATA:-$HOME/.cache/gdv}"
export GDV_TOOLS
PATH="$GDV_TOOLS/go-$GO_VERSION/bin:$GDV_TOOLS/bin:$PATH"
export PATH
export GOTOOLCHAIN=local

# Limit the load: locally at most 4 cores and nice; set GDV_CORES for more
default_cores() {
  local n
  n="$(nproc 2>/dev/null || sysctl -n hw.ncpu 2>/dev/null || echo 2)"
  [ "$n" -le 4 ] || n=4
  echo "$n"
}
CORES="${GDV_CORES:-$(default_cores)}"
NICE="${GDV_NICE:-10}"

usage() {
  cat <<'HELP'
Usage: ./dev.sh <command> [options]

Setup
  install                Installs the tools into ~/.local/gdv-tools (Go, golangci-lint, govulncheck, gremlins, shellcheck)
                         and runs `git config core.hooksPath .githooks`
  catalog                Downloads what scripts/sources.tsv lists (2005, 2007, 2009, 2013, 2015, 2018 and 2023 record and appendix pages, the pages of the broker statements, sample files, the version directory and handbooks as
                         counter-checks, test files of other projects, insurer documents) into ${GDV_DATA:-~/.cache/gdv} if missing, then the name lists;
                         resumes, verifies SHA-256, reports CHANGED (file, old and new hash, never overwritten), MOVED (redirect) and VANISHED
                         (gone, not in web.archive.org either); with GDV_OFFLINE=1 nothing is downloaded, the files are only checked
  catalog-build          Builds the catalog file ${GDV_DATA:-~/.cache/gdv}/catalog.gdv from the pages of the seven releases and of the broker statements (after `catalog`), compared with the
                         version directory when it is there
  catalog-gen [dir]      Writes the description as Go source for package catalog (the files data_*.go, one per record type) into an empty directory
                         (default ${GDV_DATA:-~/.cache/gdv}/catalog-gen/go), from the same pages as catalog-build. The code in
                         catalog/ was transferred once and is maintained by hand: this is for adding a future GDV release (generate, review, merge by hand;
                         CONTRIBUTING.md), and it never overwrites a file.
  fixtures [-check]      Regenerates testdata/fixtures (the invented GDV files and their MANIFEST) from the catalog file (after catalog-build);
                         -check changes nothing and says which files differ. `check` runs the same comparison as a test.
  names                  Fetches once into ${GDV_DATA}/extern/names the public lists of German surnames (Wiktionary) and places (Wikidata)
                         that the test of the invented words compares with; never committed (scripts/names-sources.tsv: link and hash; `catalog` fetches them too)
  xport-diff [file...]   Differential test against gdv.xport: runs its released jars (kind `tool` of sources.tsv, fetched by `catalog`) on the fixtures
                         and on the sample and third-party files of the cache (or on the files given) and lists the differences per kind, record type, part and
                         position, counts only; XML and neutral forms stay in ${GDV_DATA}/xport. Skipped, visibly, without Java 17 or the jars; not part of `check`
  catalog-manifest       Regenerates scripts/sources.tsv from the index pages (downloads everything, replaces cached files)

Develop
  fmt                    formats (gofumpt, goimports)
  lint                   golangci-lint
  test [args]            go test -race -shuffle=on, the real-data tests (TestReal*) without -race (without arguments: ./...)
  cover                  coverage per package as a table; thresholds in scripts/coverage-threshold.txt
  fuzz [duration]        all fuzz targets one after another, <duration> each (default 30s), throttled
  mutation [package] [gremlins flags]   mutation tests with gremlins (default: the whole module); flags such as --test-selection --workers 3 go to it
  vuln                   govulncheck
  check                  everything: format, go mod tidy, license lines, no internal words (list outside the tree, GDV_INTERNAL_WORDS), tests named in the documents, vet, lint, tests with -race, coverage, short fuzzing, shellcheck, shell tests
                         Tests that need the catalog run when the catalog is present and are visibly skipped when it is
                         missing; check sets GDV_REQUIRE=1 when the catalog is there, which turns a skip into an error.

Release
  release [vX.Y.Z] [--draft] [--tag] [--dry-run]
                         Derives the next version from the Conventional Commits since the last tag (breaking: major, but minor while on v0.x;
                         feat: minor; fix and perf: patch; v0.1.0 when there is no tag), refuses a version that does not match, and prints the
                         CHANGELOG section it drafts from the commits. Without a flag nothing changes.
                         --draft writes the draft into CHANGELOG.md (edit it by hand, commit it on main)
                         --tag creates the tag locally; only on a clean main with a CHANGELOG section for the version and a green check
                         --dry-run with --draft or --tag shows what would happen. Nothing is ever pushed.
  changelog-section vX.Y.Z   prints the CHANGELOG section of a version
  help                   this text

Options for test, cover, check, fuzz, mutation
  --wait[=<minutes>]     waits for the lock (default 30) instead of aborting

Environment: GDV_DATA (data folder, passed on to the tests), GDV_OFFLINE (1 = never download, also not for `test`), GDV_CORES (at most 4 locally),
GDV_TOOLS (default ~/.local/gdv-tools), GDV_LOCK (path of the lock), GDV_REQUIRE (1 = missing catalog is an error),
GDV_XPORT_JAVA, GDV_XPORT_TIMEOUT, GDV_XPORT_DIFF (xport-diff), GDV_INTERNAL_WORDS (list of words that must not be in the tree).
HELP
}

# --- Prerequisites -----------------------------------------------------------------------------------------------------

check_tools() { # check_tools <names...>: go golangci-lint govulncheck gremlins
  local n v rc=0
  for n in "$@"; do
    case "$n" in
      go) v="$(go version 2>/dev/null | awk '{print $3}')"
        [ "$v" = "go$GO_VERSION" ] || { echo "Go ${v:-missing} instead of go$GO_VERSION" >&2; rc=1; } ;;
      golangci-lint) v="$(golangci-lint version --short 2>/dev/null | sed 's/^v//' || true)"
        [ "$v" = "$GOLANGCI_LINT_VERSION" ] || { echo "golangci-lint ${v:-missing} instead of $GOLANGCI_LINT_VERSION" >&2; rc=1; } ;;
      *) [ -x "$GDV_TOOLS/bin/$n" ] || { echo "$n is missing" >&2; rc=1; } ;;
    esac
  done
  [ "$rc" = 0 ] || echo "Tools are missing or differ - ./dev.sh install" >&2
  return "$rc"
}

# Run with nice and limited cores
run() { nice -n "$NICE" env GOMAXPROCS="$CORES" "$@"; }

# -race needs cgo and thus a C compiler; if it is missing (e.g. in a minimal container), the test runs without and says so loudly
race_flag() {
  if [ "$(go env CGO_ENABLED)" = 1 ] && { command -v "$(go env CC)" >/dev/null 2>&1 || command -v cc >/dev/null 2>&1; }; then
    echo "-race"
  else
    echo "WARNING: no C compiler found - tests run WITHOUT -race." >&2
    echo ""
  fi
}

# Lock for heavy runs; WAIT_MIN 0 = abort if busy
begin_heavy() {
  [ "${GDV_NO_LOCK:-0}" = 1 ] && return 0
  local who
  who="$(git config user.name 2>/dev/null || true)"; [ -n "$who" ] || who="${USER:-unknown}"
  lock_take "${WAIT_MIN:-0}" "$who" || return 1
  trap lock_release EXIT
  trap 'exit 143' HUP INT TERM
}

# test, fuzz, mutation: a missing or changed source only warns (tests that need it skip visibly; a fresh clone without network
# still runs the others); check is strict
prepare_data() { catalog_fetch || echo "Warning: GDV sources are incomplete (./dev.sh catalog); tests that need them are skipped." >&2; return 0; }
prepare_data_strict() { catalog_fetch || { echo "GDV sources are missing or changed (./dev.sh catalog)." >&2; return 1; }; }

# catalog: every file of the manifest, then the public name lists (optional: a failure of them is only a note)
command_catalog() {
  local rc=0
  catalog_fetch || rc=$?
  names_fetch "$GDV_DATA" || echo "Note: the name lists could not be fetched (./dev.sh names); the check of the invented words needs them." >&2
  return "$rc"
}

# With the catalog present the mandatory tests must run: a skip becomes an error
require_catalog() { if catalog_present; then export GDV_REQUIRE=1; fi; }

# --- Single steps ------------------------------------------------------------------------------------------------------

step_fmt_check() {
  local out
  out="$(run golangci-lint fmt --diff)" || return 1
  [ -z "$out" ] || { echo "$out" | head -n 60; echo "Not formatted - ./dev.sh fmt"; return 1; }
}
step_tidy() { go mod tidy -diff || { echo "go.mod/go.sum not tidy - go mod tidy"; return 1; }; }
step_vet() { run go vet -p "$CORES" ./...; }
step_lint() { run golangci-lint run --concurrency "$CORES" ./...; }
# test_run <profile>: tests with a coverage profile. The tests of the official files (TestReal*) read hundreds of pages, which
# -race makes them 15 times slower (104 s against 7 s for the whole run's real-data tests) without finding anything: the race
# detector looks at the code under test, and those tests run the same code as the others. They run in a second step without
# -race; the two profiles are merged (counts added per block). `./dev.sh test` splits the same way (test_plain).
test_run() {
  local race rc=0 fast slow
  race="$(race_flag)"
  fast="$1.fast"; slow="$1.slow"
  # shellcheck disable=SC2086 # $race is empty or exactly one flag
  run go test $race -shuffle=on -skip '^TestReal' -covermode=atomic -coverprofile="$fast" -cover -p "$CORES" ./... || rc=$?
  run go test -shuffle=on -run '^TestReal' -covermode=atomic -coverprofile="$slow" -cover -p "$CORES" ./... || rc=$?
  [ "$rc" = 0 ] || return "$rc"
  echo "mode: atomic" >"$1"
  cat "$fast" "$slow" | grep -v '^mode:' | awk '{ n[$1" "$2] += $3 } END { for (k in n) print k, n[k] }' | sort >>"$1"
}
# test_plain <go test arguments>: the tests as test_run splits them, TestReal* without -race. Arguments that choose tests
# (-run, -skip) are the caller's: then one run with -race, as asked.
test_plain() {
  local race rc=0 arg
  race="$(race_flag)"
  for arg in "$@"; do
    case "$arg" in
      -run | -run=* | -skip | -skip=*)
        # shellcheck disable=SC2086 # $race is empty or exactly one flag
        run go test $race -shuffle=on -p "$CORES" "$@"
        return ;;
    esac
  done
  # shellcheck disable=SC2086 # $race is empty or exactly one flag
  run go test $race -shuffle=on -skip '^TestReal' -p "$CORES" "$@" || rc=$?
  run go test -shuffle=on -run '^TestReal' -p "$CORES" "$@" || rc=$?
  return "$rc"
}
step_cover() { cover_report "$1" "$ROOT/scripts/coverage-threshold.txt" "$MODULE"; }

# fuzz_all <duration>: every fuzz target one after another
fuzz_all() {
  local duration="$1" pkg target rc=0 list n=0 line
  list="$(go test -list '^Fuzz' ./... 2>&1)" || { echo "$list"; return 1; }
  local targets=()
  while IFS= read -r line; do
    case "$line" in
      Fuzz*) targets+=("$line") ;;
      ok*"$MODULE"*) pkg="$(printf '%s\n' "$line" | awk '{print $2}')"
        for target in ${targets[@]+"${targets[@]}"}; do
          echo "-- $target in $pkg ($duration)"
          run go test -run '^$' -fuzz "^${target}\$" -fuzztime "$duration" -fuzzminimizetime=5s -parallel 2 "$pkg" || rc=1
          n=$((n + 1))
        done
        targets=() ;;
    esac
  done <<<"$list"
  echo "Fuzz targets run: $n"
  return "$rc"
}

shell_files() { # all shell scripts of the repo
  ls dev.sh scripts/*.sh scripts/test/*.sh .githooks/*
}
step_public() { publiccheck_check "$ROOT"; }
step_doctests() { doctests_check "$ROOT"; }
step_spdx() {
  local bad
  # shellcheck disable=SC2046 # file names without blanks
  bad="$(files_without_spdx $(git ls-files '*.go'))"
  [ -z "$bad" ] || { echo "Missing '// SPDX-License-Identifier: MIT' as first line:"; echo "$bad"; return 1; }
}
step_shellcheck() {
  if [ -x "$GDV_TOOLS/bin/shellcheck" ] || command -v shellcheck >/dev/null 2>&1; then
    # shellcheck disable=SC2046 # file names without blanks
    shellcheck --rcfile scripts/.shellcheckrc -x $(shell_files)
  else
    echo "shellcheck is missing - skipped (./dev.sh install)."
  fi
}
step_shell_tests() {
  local t rc=0
  for t in scripts/test/*_test.sh; do
    echo "-- $t"
    bash "$t" || rc=1
  done
  return "$rc"
}

# --- check -------------------------------------------------------------------------------------------------------------

RESULTS=()
CHECK_PROFILE=""
step() { # step <title> <function> [args]
  local title="$1" t0=$SECONDS rc=0
  shift
  echo
  echo "== $title =="
  "$@" || rc=$?
  if [ "$rc" = 0 ]; then RESULTS+=("ok    $title ($((SECONDS - t0)) s)"); else RESULTS+=("RED   $title ($((SECONDS - t0)) s)"); fi
  return 0
}

command_check() {
  local red=0 e
  check_tools go golangci-lint || return 1
  prepare_data_strict || return 1
  require_catalog
  CHECK_PROFILE="$(mktemp "${TMPDIR:-/tmp}/gdv-check.XXXXXX")"
  trap 'rm -f "$CHECK_PROFILE"; lock_release' EXIT
  step "Formatting (gofumpt, goimports)" step_fmt_check
  step "go mod tidy" step_tidy
  step "License line in every Go file" step_spdx
  step "No internal words in the tree" step_public
  step "Tests named in the documents exist" step_doctests
  step "go vet" step_vet
  step "golangci-lint" step_lint
  step "Tests (-shuffle=on, with -race where possible)" test_run "$CHECK_PROFILE"
  step "Coverage per package" step_cover "$CHECK_PROFILE"
  step "Fuzzing of the seeds (short)" fuzz_all 3s
  step "shellcheck" step_shellcheck
  step "Shell tests" step_shell_tests
  echo
  echo "== Result =="
  for e in "${RESULTS[@]}"; do
    echo "$e"
    case "$e" in RED*) red=1 ;; esac
  done
  if [ "$red" = 0 ]; then echo "CHECK GREEN"; else echo "CHECK RED"; fi
  return "$red"
}

# --- Commands ----------------------------------------------------------------------------------------------------------

command_install() {
  install_tools "$GDV_TOOLS" "$ROOT" || return 1
  if [ -d "$ROOT/.git" ] || git -C "$ROOT" rev-parse --git-dir >/dev/null 2>&1; then
    git -C "$ROOT" config core.hooksPath .githooks && echo "Git hooks active (core.hooksPath = .githooks)."
  fi
}

# --- Entry point -------------------------------------------------------------------------------------------------------

main() {
  local command="${1:-help}" a rc=0
  [ "$#" -eq 0 ] || shift
  WAIT_MIN=0
  local rest=()
  for a in "$@"; do
        case "$a" in
      --wait) WAIT_MIN=30 ;;
      --wait=*) WAIT_MIN="${a#--wait=}"
        case "$WAIT_MIN" in '' | *[!0-9]*) echo "--wait=<minutes>: whole number expected" >&2; return 1 ;; esac ;;
    esac
    rest+=("$a")
  done
  case "$command" in help | -h | --help) usage; return 0 ;; esac
  case "$command" in
    test | cover | check | fuzz | mutation)
      # --wait belongs to dev.sh, not to go test
      local local_args=()
      for a in ${rest[@]+"${rest[@]}"}; do
        case "$a" in --wait | --wait=*) ;; *) local_args+=("$a") ;; esac
      done
      rest=(${local_args[@]+"${local_args[@]}"})
      ;;
  esac
  rc=0
  case "$command" in
    install) command_install ;;
    catalog) command_catalog ;;
    catalog-build) check_tools go && prepare_data_strict && catalog_build ;;
    catalog-gen) check_tools go && prepare_data_strict && catalog_gen ${rest[@]+"${rest[@]}"} ;;
    names) names_fetch "$GDV_DATA" ;;
    fixtures) check_tools go && run go run ./internal/cmd/gdvfixtures ${rest[@]+"${rest[@]}"} ;;
    xport-diff) check_tools go && xport_diff ${rest[@]+"${rest[@]}"} ;;
    catalog-manifest) sources_generate "$SOURCES_BASE_URL" "$ROOT/scripts/sources-extra.tsv" "$ROOT/scripts/sources.tsv" ;;
    fmt) check_tools golangci-lint go && run golangci-lint fmt ;;
    lint) check_tools golangci-lint go && step_lint ;;
    vuln) check_tools go govulncheck && govulncheck ./... ;;
    test)
      check_tools go && prepare_data && begin_heavy || return 1
      if [ "${#rest[@]}" -eq 0 ]; then rest=(./...); fi
      test_plain "${rest[@]}" || rc=$? ;;
    cover)
      check_tools go && prepare_data && begin_heavy || return 1
      local out
      out="$(mktemp "${TMPDIR:-/tmp}/gdv-cover.XXXXXX")"
      test_run "$out" || { rm -f "$out"; return 1; }
      echo
      step_cover "$out" || rc=$?
      rm -f "$out"
      return "$rc" ;;
    fuzz)
      check_tools go && prepare_data && begin_heavy || return 1
      fuzz_all "${rest[0]:-30s}" ;;
    mutation)
      check_tools go gremlins && prepare_data && begin_heavy || return 1
      # the first argument is the package unless it is a flag
      case "${rest[0]:-}" in
        '' | -*) run gremlins unleash ./... ${rest[@]+"${rest[@]}"} ;;
        *) run gremlins unleash "${rest[0]}" ${rest[@]+"${rest[@]:1}"} ;;
      esac ;;
    check) begin_heavy || return 1; command_check ;;
    release) command_release ${rest[@]+"${rest[@]}"} ;;
    changelog-section) changelog_section "${rest[0]:?version missing}" "$ROOT/CHANGELOG.md" ;;
    *) echo "Unknown command: $command" >&2; usage >&2; return 1 ;;
  esac
  return "$rc"
}

main "$@"
