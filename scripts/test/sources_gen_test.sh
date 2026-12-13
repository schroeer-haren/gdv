#!/usr/bin/env bash
# shellcheck disable=SC2015,SC2016 # A && B || C is intended; text in single quotes is intended
# Tests for scripts/sources-gen.sh: the manifest is generated from the two index pages (local files, never the real site).
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/install.sh
. "$here/../install.sh"
# shellcheck source=scripts/catalog.sh
. "$here/../catalog.sh"
# shellcheck source=scripts/sources-gen.sh
. "$here/../sources-gen.sh"

tmp="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/gdv-gentest.XXXXXX")" && pwd)"
T_CLEANUP='rm -rf "$tmp"'
export GDV_FETCH_DELAY=0 GDV_FETCH_PROTO='=file' GDV_DATA="$tmp/data" GDV_FETCH_URL_PATTERN='*'
TAB="$(printf '\t')"

# two releases, newest first; the pages of the older one differ in content only
SOURCES_RELEASES="2023 2018"
SOURCES_STATEMENTS=""
site="$tmp/site/rel2023"
site18="$tmp/site/rel2018"
mkdir -p "$site" "$site18"
cat >"$site/samenue.html" <<'EOS'
<html><body><A HREF="../../index.htm">home</A>
<a href="ds0002.htm">2</a> <a href="ds0001.htm">1</a> <A HREF="ds0220.010.13.1.htm">3</A>
<a href="ds0001.htm">1 again</a> <a href="anlmenue.html">appendices</a>
<a href="https://example.org/ds9999.htm">elsewhere</a> <a href="../../bestand/faq.html">faq</a>
</body></html>
EOS
cat >"$site/anlmenue.html" <<'EOS'
<html><body><a href="anl10.htm">x</a> <a href="anl2.htm">y</a><a href="anl2.htm">y</a> <a href="samenue.html">back</a></body></html>
EOS
for f in ds0001.htm ds0002.htm ds0220.010.13.1.htm anl10.htm anl2.htm; do printf 'content of %s\n' "$f" >"$site/$f"; done
cp "$site/samenue.html" "$site/anlmenue.html" "$site18/"
for f in ds0001.htm ds0002.htm ds0220.010.13.1.htm anl10.htm anl2.htm; do printf '2018 content of %s\n' "$f" >"$site18/$f"; done
printf 'zip bytes\n' >"$tmp/site/pkg.zip"
printf 'sample bytes\n' >"$tmp/site/s.txt"
{
  printf '%s\t%s\t%s\t%s\n' "file://$tmp/site/pkg.zip" source/pkg.zip counter-check "extra license"
  printf '%s\t%s\t%s\t%s\n' "file://$tmp/site/s.txt" source/s.txt sample "sample license"
} >"$tmp/extra.tsv"

out="$tmp/sources.tsv"
rc=0; msg="$(sources_generate "file://$tmp/site" "$tmp/extra.tsv" "$out" 2>&1)" || rc=$?
equal gen-rc 0 "$rc"
[ "$rc" = 0 ] || echo "$msg"

# the generated manifest is one the downloader accepts
GDV_SOURCES="$out" succeeds gen-valid catalog_check_manifest
targets="$(grep -v '^#' "$out" | cut -f3 | tr '\n' ' ')"
equal gen-targets "source/pkg.zip source/s.txt source/rel2023/samenue.html source/rel2023/anlmenue.html source/rel2023/ds0001.htm source/rel2023/ds0002.htm source/rel2023/ds0220.010.13.1.htm source/rel2023/anl2.htm source/rel2023/anl10.htm source/rel2018/samenue.html source/rel2018/anlmenue.html source/rel2018/ds0001.htm source/rel2018/ds0002.htm source/rel2018/ds0220.010.13.1.htm source/rel2018/anl2.htm source/rel2018/anl10.htm " "$targets"
# kinds, urls and hashes
row() { grep -F "$TAB$1$TAB" "$out"; }
equal gen-kind-index "index" "$(row source/rel2023/samenue.html | cut -f4)"
equal gen-kind-page "record-page" "$(row source/rel2023/ds0001.htm | cut -f4)"
equal gen-kind-appendix "appendix" "$(row source/rel2023/anl10.htm | cut -f4)"
equal gen-kind-extra "counter-check" "$(row source/pkg.zip | cut -f4)"
equal gen-url "file://$site/ds0001.htm" "$(row source/rel2023/ds0001.htm | cut -f1)"
equal gen-hash "$(sha256_of "$site/ds0001.htm")" "$(row source/rel2023/ds0001.htm | cut -f2)"
# a page of the older release comes from its own directory and is a record page of its own
equal gen-url-2018 "file://$site18/ds0001.htm" "$(row source/rel2018/ds0001.htm | cut -f1)"
equal gen-kind-page-2018 "record-page" "$(row source/rel2018/ds0001.htm | cut -f4)"
equal gen-kind-appendix-2018 "appendix" "$(row source/rel2018/anl10.htm | cut -f4)"
equal gen-hash-2018 "$(sha256_of "$site18/ds0001.htm")" "$(row source/rel2018/ds0001.htm | cut -f2)"
equal gen-cached-2018 "2018 content of ds0001.htm" "$(cat "$GDV_DATA/source/rel2018/ds0001.htm")"
equal gen-hash-extra "$(sha256_of "$tmp/site/pkg.zip")" "$(row source/pkg.zip | cut -f2)"
# the files are in the data folder, so the next ./dev.sh catalog needs no network
equal gen-cached "content of ds0001.htm" "$(cat "$GDV_DATA/source/rel2023/ds0001.htm")"
GDV_SOURCES="$out" succeeds gen-then-present catalog_present
# running it again gives the same manifest
sources_generate "file://$tmp/site" "$tmp/extra.tsv" "$tmp/again.tsv" >/dev/null 2>&1
equal gen-stable "$(cat "$out")" "$(cat "$tmp/again.tsv")"
# politeness: the generator pauses between its downloads like the downloader does (it once did not, because the counter lived in a
# command substitution; the AXA server cut the connection). `sleep` is a stub that logs; 2 extras and 7 files for each of two releases = 16 requests, 15 pauses
mkdir -p "$tmp/sleepbin"
printf '#!/usr/bin/env bash\necho "$*" >>"%s/sleep.log"\n' "$tmp" >"$tmp/sleepbin/sleep"
chmod +x "$tmp/sleepbin/sleep"
: >"$tmp/sleep.log"
PATH="$tmp/sleepbin:$PATH" sources_generate "file://$tmp/site" "$tmp/extra.tsv" "$tmp/paced.tsv" >/dev/null 2>&1
equal gen-pauses 15 "$(wc -l <"$tmp/sleep.log" | tr -d ' ')"

# the broker statements: their pages are below <statement url>/rel<year>/ and go to source/vmabrech/rel<year>/, like a release
vm="$tmp/vm/rel2005"
mkdir -p "$vm"
printf '<a href="ds3001.htm">3001</a> <a href="ds3999.htm">3999</a> <a href="anlmenue.html">appendices</a>\n' >"$vm/samenue.html"
printf '<a href="anl1.htm">1</a> <a href="samenue.html">back</a>\n' >"$vm/anlmenue.html"
for f in ds3001.htm ds3999.htm anl1.htm; do printf 'statement %s\n' "$f" >"$vm/$f"; done
SOURCES_STATEMENTS="2005" SOURCES_STATEMENT_URL="file://$tmp/vm" sources_generate "file://$tmp/site" "$tmp/extra.tsv" "$tmp/statements.tsv" >/dev/null 2>&1
GDV_SOURCES="$tmp/statements.tsv" succeeds statements-valid catalog_check_manifest
targets="$(grep -v '^#' "$tmp/statements.tsv" | cut -f3 | grep vmabrech | tr '\n' ' ')"
equal statements-targets "source/vmabrech/rel2005/samenue.html source/vmabrech/rel2005/anlmenue.html source/vmabrech/rel2005/ds3001.htm source/vmabrech/rel2005/ds3999.htm source/vmabrech/rel2005/anl1.htm " "$targets"
row() { grep -F "$TAB$1$TAB" "$tmp/statements.tsv"; }
equal statements-kind-index "index" "$(row source/vmabrech/rel2005/samenue.html | cut -f4)"
equal statements-kind-page "record-page" "$(row source/vmabrech/rel2005/ds3001.htm | cut -f4)"
equal statements-kind-appendix "appendix" "$(row source/vmabrech/rel2005/anl1.htm | cut -f4)"
equal statements-url "file://$vm/ds3001.htm" "$(row source/vmabrech/rel2005/ds3001.htm | cut -f1)"
equal statements-hash "$(sha256_of "$vm/ds3999.htm")" "$(row source/vmabrech/rel2005/ds3999.htm | cut -f2)"
equal statements-cached "statement ds3001.htm" "$(cat "$GDV_DATA/source/vmabrech/rel2005/ds3001.htm")"
# without the statements the manifest has none of them
equal statements-off "0" "$(grep -c vmabrech "$out" || true)"
row() { grep -F "$TAB$1$TAB" "$out"; }

# a page that cannot be fetched stops the run and leaves an existing manifest untouched
printf 'old manifest\n' >"$tmp/keep.tsv"
rm "$site/ds0002.htm"
rc=0; msg="$(sources_generate "file://$tmp/site" "$tmp/extra.tsv" "$tmp/keep.tsv" 2>&1)" || rc=$?
equal gen-fail-rc 1 "$rc"
contains gen-fail-name "$msg" "ds0002.htm"
equal gen-fail-keeps "old manifest" "$(cat "$tmp/keep.tsv")"

# an index without links is an error (a changed page layout must not produce an empty manifest)
printf '<html>nothing</html>\n' >"$site/samenue.html"
rc=0; msg="$(sources_generate "file://$tmp/site" "$tmp/extra.tsv" "$tmp/empty.tsv" 2>&1)" || rc=$?
equal gen-empty-rc 1 "$rc"
contains gen-empty-msg "$msg" "samenue.html"

# the manifest records the day it was made (the archive fallback asks for the snapshot closest to it)
grep -Eq '^# fetched: [0-9]{8}$' "$out" && ok || fail "manifest has no '# fetched: YYYYMMDD' line"

# no appendix links: an error naming anlmenue.html
printf '<a href="ds0001.htm">1</a>\n' >"$site/samenue.html"; printf 'content\n' >"$site/ds0001.htm"
printf '<html>nothing</html>\n' >"$site/anlmenue.html"
rc=0; msg="$(sources_generate "file://$tmp/site" "$tmp/extra.tsv" "$tmp/noanl.tsv" 2>&1)" || rc=$?
equal gen-noanl-rc 1 "$rc"
contains gen-noanl-msg "$msg" "anlmenue.html"
[ ! -e "$tmp/noanl.tsv" ] && ok || fail "manifest written despite the error"

# a missing extras file is an error, not an empty list
printf '<a href="anl1.htm">1</a>\n' >"$site/anlmenue.html"; printf 'content\n' >"$site/anl1.htm"
rc=0; msg="$(sources_generate "file://$site" "$tmp/no-such-extras.tsv" "$tmp/noextra.tsv" 2>&1)" || rc=$?
equal gen-noextras-rc 1 "$rc"
[ ! -e "$tmp/noextra.tsv" ] && ok || fail "manifest written without the extras file"

# GDV_OFFLINE=1 refuses to regenerate (it downloads every page) and leaves the target alone
printf 'keep\n' >"$tmp/offline.tsv"
rc=0; msg="$(GDV_OFFLINE=1 sources_generate "file://$tmp/site" "$tmp/extra.tsv" "$tmp/offline.tsv" 2>&1)" || rc=$?
equal offline-refused-rc 1 "$rc"
contains offline-refused-msg "$msg" "GDV_OFFLINE=1"
equal offline-refused-kept "keep" "$(cat "$tmp/offline.tsv")"

# an index of the older release without links is an error too, and names the release
printf '<html>nothing</html>\n' >"$site18/anlmenue.html"
printf '<html><a href="ds0001.htm">1</a><a href="anlmenue.html">a</a></html>\n' >"$site/samenue.html"
printf '<html><a href="anl2.htm">y</a></html>\n' >"$site/anlmenue.html"
rc=0; msg="$(sources_generate "file://$tmp/site" "$tmp/extra.tsv" "$tmp/empty18.tsv" 2>&1)" || rc=$?
equal gen-empty-18-rc 1 "$rc"
contains gen-empty-18-msg "$msg" "rel2018/anlmenue.html"

# the real manifest covers release 2015 as well
# shellcheck source=scripts/sources-gen.sh
rel="$(unset SOURCES_RELEASES; . "$here/../sources-gen.sh"; echo "$SOURCES_RELEASES")"
equal default-releases "2023 2018 2015 2013 2009 2007 2005" "$rel"
# the real manifest has the statements of release 2005 (the pages come from the generator, the PDFs from the extras)
# shellcheck source=scripts/sources-gen.sh disable=SC2031
stm="$(unset SOURCES_STATEMENTS; . "$here/../sources-gen.sh"; echo "$SOURCES_STATEMENTS")"
equal default-statements "2005" "$stm"
for target in source/vmabrech/satzbeschreib2005.zip source/vmabrech/logischestruktur2005.pdf source/vmabrech/verfahren2005.pdf; do
  grep -q "${TAB}${target}${TAB}counter-check${TAB}" "$here/../sources-extra.tsv" && ok || fail "no $target in sources-extra.tsv"
done
