#!/usr/bin/env bash
# Lock: at most one heavy run per machine (and user). Atomic via a symlink whose target holds "pid|who|time";
# a lock of a dead process is taken over. Sourced by dev.sh; test: scripts/test/lock_test.sh.

LOCK_OWN=""

lock_path() { echo "${GDV_LOCK:-$HOME/.cache/gdv/lock}"; }

# lock_take <wait_minutes> <who>: 0 = locked, 1 = busy (message on stderr)
lock_take() {
  local who="${2:-unknown}" path target pid info end=$((SECONDS + ${1:-0} * 60)) reported=0
  path="$(lock_path)"
  mkdir -p "$(dirname "$path")" || return 1
  target="$$|$who|$(date +%H:%M:%S)"
  while ! ln -s "$target" "$path" 2>/dev/null; do
    info="$(readlink "$path" 2>/dev/null || true)"
    if [ -z "$info" ]; then continue; fi
    pid="${info%%|*}"
    if ! kill -0 "$pid" 2>/dev/null; then
      # the owner is gone: remove only this one lock, if it is still the same
      [ "$(readlink "$path" 2>/dev/null || true)" != "$info" ] || rm -f "$path"
      continue
    fi
    if [ "$SECONDS" -ge "$end" ]; then
      echo "Busy: another run (${info#*|}, PID $pid) holds the lock. Use --wait[=<minutes>] to wait." >&2
      return 1
    fi
    [ "$reported" = 1 ] || { echo "Waiting for the lock (${info#*|}) ..." >&2; reported=1; }
    sleep 2
  done
  LOCK_OWN="$target"
  return 0
}

lock_release() {
  local path
  [ -n "$LOCK_OWN" ] || return 0
  path="$(lock_path)"
  [ "$(readlink "$path" 2>/dev/null || true)" != "$LOCK_OWN" ] || rm -f "$path"
  LOCK_OWN=""
}
