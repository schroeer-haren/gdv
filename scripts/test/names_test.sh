#!/usr/bin/env bash
# Tests for scripts/names.sh: the parts that need no network (reading answers, comparing with the manifest).
# shellcheck disable=SC2016 # text in single quotes is intended
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/names.sh
. "$here/../names.sh"
# shellcheck source=scripts/install.sh
. "$here/../install.sh"
# shellcheck source=scripts/catalog.sh
. "$here/../catalog.sh"
tmp="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/gdv-names.XXXXXX")" && pwd -P)"
T_CLEANUP='rm -rf "$tmp"'

answer='{"continue":{"cmcontinue":"page|4245|99","continue":"-||"},"query":{"categorymembers":[{"pageid":1,"ns":0,"title":"Aab"},{"pageid":2,"ns":0,"title":"Müller"},{"pageid":3,"ns":0,"title":"Verzeichnis:X\"y"}]}}'
equal titles "Aab
Müller" "$(printf '%s' "$answer" | names_titles)"
equal continue "page|4245|99" "$(printf '%s' "$answer" | names_continue)"
equal no-continue "" "$(printf '%s' '{"batchcomplete":""}' | names_continue)"
# dev.sh runs with set -e and pipefail: no token on the last page must not count as a failure and end the download
last_page() ( set -o pipefail; printf '%s' '{"batchcomplete":""}' | names_continue )
succeeds last-page last_page

mkdir -p "$tmp/data/extern/names"
printf 'a\n' >"$tmp/data/extern/names/surnames.txt"
printf 'b\n' >"$tmp/data/extern/names/places.txt"
manifest="$tmp/manifest.tsv"
T="$(printf '\t')"
printf '# comment\nhttps://example.org/s%s%s%sextern/names/surnames.txt%snames%slicense\nhttps://example.org/p%s%s%sextern/names/places.txt%snames%slicense\n' \
  "$T" "$(names_sha256 "$tmp/data/extern/names/surnames.txt")" "$T" "$T" "$T" "$T" "$(names_sha256 "$tmp/data/extern/names/places.txt")" "$T" "$T" "$T" >"$manifest"
succeeds verify-same names_verify "$tmp/data" "$manifest"
printf 'changed\n' >"$tmp/data/extern/names/places.txt"
out="$(names_verify "$tmp/data" "$manifest" || true)"
contains verify-changed "$out" "CHANGED extern/names/places.txt"
fails verify-changed-status names_verify "$tmp/data" "$manifest"
rm "$tmp/data/extern/names/surnames.txt"
contains verify-missing "$(names_verify "$tmp/data" "$manifest" || true)" "MISSING extern/names/surnames.txt"
# the committed manifest of the lists has the columns of every manifest (url, sha256, target, kind, license), kind names, targets below extern/names
GDV_SOURCES="$here/../names-sources.tsv" succeeds committed-shape catalog_check_manifest
equal committed-kinds "names" "$(grep -v '^#' "$here/../names-sources.tsv" | cut -f4 | sort -u)"
equal committed-targets "extern/names/places.txt extern/names/surnames.txt" "$(grep -v '^#' "$here/../names-sources.tsv" | cut -f3 | sort | tr '\n' ' ' | sed 's/ $//')"
# an aborted download goes on with the next page: nothing is fetched twice, nothing is lost
resume() (
  curl() {
    printf '%s\n' "${!#}" >>"$tmp/urls"
    case "${!#}" in
      *cmcontinue=two) [ -e "$tmp/up" ] && printf '%s' '{"query":[{"title":"Zwei"}]}' ;;
      *) printf '%s' '{"continue":{"cmcontinue":"two"},"query":[{"title":"Eins"}]}' ;;
    esac
  }
  sleep() { :; }
  names_fetch "$tmp/resume" 2>/dev/null
)
mkdir -p "$tmp/resume/extern/names" && printf 'x\n' >"$tmp/resume/extern/names/places.txt"
fails resume-aborted resume
: >"$tmp/up" && : >"$tmp/urls"
succeeds resume-goes-on resume
equal resume-names "Eins
Zwei" "$(cat "$tmp/resume/extern/names/surnames.txt")"
equal resume-one-request 1 "$(wc -l <"$tmp/urls" | tr -d ' ')"
if [ -e "$tmp/resume/extern/names/surnames.txt.token" ]; then fail "the token stays behind"; else ok; fi
# offline: nothing is downloaded, nothing is made
out="$(GDV_OFFLINE=1 names_fetch "$tmp/none" 2>&1)"
contains offline "$out" "nothing is downloaded"
if [ -e "$tmp/none" ]; then fail "offline made a folder"; else ok; fi
