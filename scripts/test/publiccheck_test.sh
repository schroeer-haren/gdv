#!/usr/bin/env bash
# shellcheck disable=SC2016 # text in single quotes is intended
# Tests for scripts/publiccheck.sh: internal words fail, clean files and the exempt files pass.
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/publiccheck.sh
. "$here/../publiccheck.sh"
tmp="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/gdv-public.XXXXXX")" && pwd -P)"
T_CLEANUP='rm -rf "$tmp" "$tmp.words"'

words="$tmp.words"
printf '%s\n' '# comment' 'secrethost' 'real (policy|names)' >"$words"
export GDV_INTERNAL_WORDS="$words"
git -C "$tmp" init -q
printf 'A library.\n' >"$tmp/README.md"
succeeds clean publiccheck_check "$tmp"

printf 'runs on SecretHost\n' >"$tmp/doc.md"
fails word publiccheck_check "$tmp"
out="$(publiccheck_check "$tmp" 2>&1)" || true
contains names-the-file "$out" "doc.md:1:"

printf 'fine\n' >"$tmp/doc.md"
succeeds fixed publiccheck_check "$tmp"
printf 'the real policy number\n' >"$tmp/note.txt"
fails marker publiccheck_check "$tmp"
rm "$tmp/note.txt"

# the script names the words and is exempt
mkdir -p "$tmp/scripts"
printf 'secrethost\n' >"$tmp/scripts/publiccheck.sh"
succeeds exempt publiccheck_check "$tmp"
# an ignored file is not part of the tree
printf 'x/\n' >"$tmp/.gitignore"
mkdir "$tmp/x"
printf 'secrethost\n' >"$tmp/x/a.txt"
succeeds ignored publiccheck_check "$tmp"
# without the list the check is skipped, visibly
rm "$words"
succeeds skipped publiccheck_check "$tmp"
out="$(publiccheck_check "$tmp" 2>&1)"
contains skip-says-so "$out" "skipped"
