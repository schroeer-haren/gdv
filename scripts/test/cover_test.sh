#!/usr/bin/env bash
# shellcheck disable=SC2016 # text in single quotes is intended
# Tests for scripts/cover.sh (threshold per package, table, return value).
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/cover.sh
. "$here/../cover.sh"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/gdv-covertest.XXXXXX")"
T_CLEANUP='rm -rf "$tmp"'
m=github.com/schroeer-haren/gdv
cat >"$tmp/threshold.txt" <<'EOS'
# comment
cmd/* 70
internal/lax 50
* 90
EOS

equal s1 70 "$(cover_threshold cmd/gdv "$tmp/threshold.txt")"
equal s2 70 "$(cover_threshold cmd/gdv/sub "$tmp/threshold.txt")"
equal s3 50 "$(cover_threshold internal/lax "$tmp/threshold.txt")"
equal s4 90 "$(cover_threshold . "$tmp/threshold.txt")"
equal s5 90 "$(cover_threshold record "$tmp/threshold.txt")"
equal s6 90 "$(cover_threshold record /dev/null)"

# Profiles in the format of go test -coverprofile: <file>:<from>,<to> <statements> <count>
profile() { printf 'mode: atomic\n'; cat; }
profile >"$tmp/good.txt" <<EOP
$m/doc.go:3.1,4.2 10 1
$m/doc.go:5.1,6.2 0 0
$m/record/a.go:1.1,2.2 9 1
$m/record/a.go:3.1,4.2 1 0
$m/record/b.go:1.1,2.2 5 3
$m/cmd/gdv/main.go:1.1,2.2 71 2
$m/cmd/gdv/main.go:3.1,4.2 29 0
$m/blank/main.go:3.14,3.14 0 0
EOP
# doc.go: 10/10 = 100 %; record: 14 of 15 statements (a.go 9 + b.go 5 covered, 1 open) = 93.3 %; cmd/gdv: 71 of 100 = 71.0 %
succeeds c-good cover_report "$tmp/good.txt" "$tmp/threshold.txt" "$m"
table="$(cover_report "$tmp/good.txt" "$tmp/threshold.txt" "$m")"
contains c-table1 "$table" "93.3%"
contains c-table2 "$table" "no statements"
contains c-table3 "$table" "cmd/gdv"
contains c-table4 "$table" "71.0%"
contains c-table5 "$table" "100.0%"

# just below the threshold: red; the threshold of the cmd packages applies separately
profile >"$tmp/red.txt" <<EOP
$m/record/a.go:1.1,2.2 899 1
$m/record/a.go:3.1,4.2 101 0
EOP
fails c-red cover_report "$tmp/red.txt" "$tmp/threshold.txt" "$m"
contains c-red-text "$(cover_report "$tmp/red.txt" "$tmp/threshold.txt" "$m" || true)" "TOO LOW"
profile >"$tmp/red2.txt" <<EOP
$m/cmd/gdv/main.go:1.1,2.2 699 1
$m/cmd/gdv/main.go:3.1,4.2 301 0
EOP
fails c-red-cmd cover_report "$tmp/red2.txt" "$tmp/threshold.txt" "$m"
profile >"$tmp/equal.txt" <<EOP
$m/cmd/gdv/main.go:1.1,2.2 700 1
$m/cmd/gdv/main.go:3.1,4.2 300 0
EOP
succeeds c-exact-threshold cover_report "$tmp/equal.txt" "$tmp/threshold.txt" "$m"
# a package without any tests (count 0) is red
profile >"$tmp/notest.txt" <<EOP
$m/fresh/a.go:1.1,2.2 4 0
EOP
fails c-no-tests cover_report "$tmp/notest.txt" "$tmp/threshold.txt" "$m"
printf 'mode: atomic\n' >"$tmp/empty.txt"
succeeds c-empty cover_report "$tmp/empty.txt" "$tmp/threshold.txt" "$m"
