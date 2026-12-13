#!/usr/bin/env bash
# shellcheck disable=SC2016 # text in single quotes is intended
# Tests for scripts/doctests.sh: tests named in documents must exist.
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/doctests.sh
. "$here/../doctests.sh"
tmp="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/gdv-doctest.XXXXXX")" && pwd -P)"
T_CLEANUP='rm -rf "$tmp"'
mkdir -p "$tmp/docs/sub" "$tmp/pkg" "$tmp/.claude/worktrees/x" "$tmp/pkg/testdata"
cat >"$tmp/pkg/a_test.go" <<'EOS'
package pkg

func TestReadsIt(t *testing.T) {}
func ExampleReader() {}
func helperTest() {}
EOS
# a copy of a test in a hidden folder and in testdata is no test of the code
printf 'func TestOnlyInAWorktree(t *testing.T) {}\n' >"$tmp/.claude/worktrees/x/b_test.go"
printf 'func TestOnlyInTestdata(t *testing.T) {}\n' >"$tmp/pkg/testdata/c_test.go"
printf 'Covered by `TestReadsIt` and `ExampleReader`.\n' >"$tmp/docs/good.md"
printf 'Some `Test…` and a Testing note and Examples.\n' >"$tmp/docs/prose.md"
succeeds good doctests_check "$tmp"

printf 'Covered by `TestReadsItNot`.\n' >"$tmp/docs/sub/bad.md"
out="$(doctests_check "$tmp" 2>&1)" || true
fails missing-name doctests_check "$tmp"
equal missing-message "docs/sub/bad.md: TestReadsItNot is no test of the code" "$out"

# the root as "." (the start point is named "." and must not be pruned as a hidden folder) and as an absolute path
printf 'Covered by `TestReadsItNot`.\n' >"$tmp/docs/sub/bad.md"
out="$(cd "$tmp" && doctests_check . 2>&1)" || true
equal dot-root-message "docs/sub/bad.md: TestReadsItNot is no test of the code" "$out"
printf 'Covered by `TestReadsIt`.\n' >"$tmp/docs/sub/bad.md"
succeeds dot-root-good bash -c "cd '$tmp' && . '$here/../doctests.sh' && doctests_check ."

# a prefix of a real name is not the name
printf '`TestReads`\n' >"$tmp/docs/sub/bad.md"
fails prefix doctests_check "$tmp"
# names that only a hidden folder or testdata has are missing
printf '`TestOnlyInAWorktree` `TestOnlyInTestdata`\n' >"$tmp/docs/sub/bad.md"
out="$(doctests_check "$tmp" 2>&1)" || true
contains hidden "$out" "TestOnlyInAWorktree"
contains testdata "$out" "TestOnlyInTestdata"
# the top documents are read too
rm "$tmp/docs/sub/bad.md"
for f in CLAUDE.md README.md CONTRIBUTING.md; do
  printf '`TestGone`\n' >"$tmp/$f"
  out="$(doctests_check "$tmp" 2>&1)" || true
  contains "top-$f" "$out" "$f: TestGone"
  rm "$tmp/$f"
done
succeeds clean-again doctests_check "$tmp"

# many defined tests and the cited one first in the list, with pipefail as dev.sh runs it: grep -q leaves at the first match and a
# pipe from printf would die of SIGPIPE, which pipefail reports as a missing test
awk 'BEGIN { print "package pkg"; for (i = 0; i < 40000; i++) printf "func TestZzzFiller%05d(t *testing.T) {}\n", i }' >"$tmp/pkg/big_test.go"
printf 'func TestAaaFirst(t *testing.T) {}\n' >"$tmp/pkg/first_test.go"
printf '`TestAaaFirst`\n' >"$tmp/docs/sub/bad.md"
for i in 1 2 3 4 5; do
  succeeds "many-tests-pipefail-$i" bash -c "set -o pipefail; . '$here/../doctests.sh'; doctests_check '$tmp'"
done
