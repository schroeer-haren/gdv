#!/usr/bin/env bash
# Small test helpers for the shell tests (sourced).
set -euo pipefail
# A control variable of the caller (GDV_OFFLINE=1 ./dev.sh check) must not change what a test sees: every test sets its own.
unset GDV_OFFLINE GDV_SOURCES GDV_FETCH_DELAY GDV_FETCH_PROTO GDV_FETCH_MAXTIME GDV_FETCH_MAXSIZE GDV_FETCH_URL_PATTERN GDV_ARCHIVE_BASE GDV_REQUIRE GDV_XPORT_JAVA GDV_XPORT_TIMEOUT GDV_XPORT_DIFF
T_OK=0
T_FAIL=0
T_CLEANUP=""
trap 't_end $?' EXIT
t_end() {
  local rc="$1"
  trap - EXIT
  [ -z "$T_CLEANUP" ] || eval "$T_CLEANUP"
  if [ "$rc" != 0 ] && [ "$T_FAIL" = 0 ]; then echo "ABORT (return value $rc) in $0"; T_FAIL=$((T_FAIL + 1)); fi
  echo "Summary $(basename "$0"): $T_OK ok, $T_FAIL FAIL"
  [ "$T_FAIL" = 0 ] || exit 1
  exit 0
}
ok() { T_OK=$((T_OK + 1)); }
fail() { T_FAIL=$((T_FAIL + 1)); echo "FAIL: $*"; }
# equal <name> <expected> <actual>
equal() { if [ "$2" = "$3" ]; then ok; else fail "$1: expected \"$2\", got \"$3\""; fi; }
# succeeds <name> <command...> / fails <name> <command...>
succeeds() { local n="$1"; shift; if "$@" >/dev/null 2>&1; then ok; else fail "$n: should succeed: $*"; fi; }
fails() { local n="$1"; shift; if "$@" >/dev/null 2>&1; then fail "$n: should fail: $*"; else ok; fi; }
# contains <name> <text> <part>
contains() { case "$2" in *"$3"*) ok ;; *) fail "$1: \"$3\" is missing in \"$2\"" ;; esac; }
