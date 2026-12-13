#!/usr/bin/env bash
# shellcheck disable=SC2015,SC2016 # A && B || C is intended; text in single quotes is intended
# Tests for scripts/lock.sh: lock, busy, waiting, takeover of dead locks, release.
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/lock.sh
. "$here/../lock.sh"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/gdv-locktest.XXXXXX")"
T_CLEANUP='rm -rf "$tmp"'
export GDV_LOCK="$tmp/s/lock"

succeeds s-take lock_take 0 Anna
[ -L "$GDV_LOCK" ] && ok || fail "lock is missing"
# a second process sees it as busy and names the owner
aus="$(bash -c ". '$here/../lock.sh'; lock_take 0 Berta" 2>&1 || true)"
contains s-busy "$aus" "Busy"
contains s-owner "$aus" "Anna"
rc=0; bash -c ". '$here/../lock.sh'; lock_take 0 Berta" >/dev/null 2>&1 || rc=$?
equal s-rc 1 "$rc"
lock_release
[ ! -e "$GDV_LOCK" ] && [ ! -L "$GDV_LOCK" ] && ok || fail "lock was not released"
# a dead lock is taken over
ln -s "999999|Ghost|00:00:00" "$GDV_LOCK"
succeeds s-dead lock_take 0 Carl
equal s-new-owner "Carl" "$(readlink "$GDV_LOCK" | cut -d'|' -f2)"
# release does not remove a foreign lock
rm -f "$GDV_LOCK"; ln -s "$$|Foreign|00:00:00" "$GDV_LOCK"
lock_release
[ -L "$GDV_LOCK" ] && ok || fail "foreign lock was removed"
rm -f "$GDV_LOCK"; LOCK_OWN=""
# Waiting: the owner releases after 2 s, the waiter gets it afterwards
sleep 3 &
bg=$!
ln -s "$bg|Anna|00:00:00" "$GDV_LOCK"
t0=$SECONDS
succeeds s-wait lock_take 1 Berta
[ $((SECONDS - t0)) -ge 1 ] && ok || fail "did not wait"
wait "$bg" || true
lock_release
