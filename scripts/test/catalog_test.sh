#!/usr/bin/env bash
# shellcheck disable=SC2015,SC2016 # A && B || C is intended; text in single quotes is intended
# Tests for scripts/catalog.sh: manifest-driven download into the data folder, against file:// URLs and a local HTTP
# server. Never against gdv-online.de.
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/install.sh
. "$here/../install.sh"
# shellcheck source=scripts/catalog.sh
. "$here/../catalog.sh"

tmp="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/gdv-catalogtest.XXXXXX")" && pwd)"
SERVER_PID=""
T_CLEANUP='[ -z "$SERVER_PID" ] || kill "$SERVER_PID" 2>/dev/null; rm -rf "$tmp"'
export GDV_FETCH_DELAY=0 GDV_FETCH_PROTO='=file' GDV_FETCH_URL_PATTERN='*'

# Fake "server": a folder with files; manifest line for one file
srv="$tmp/srv"
mkdir -p "$srv/rel"
printf 'page one\n' >"$srv/rel/a.htm"
printf 'page two\n' >"$srv/rel/b.htm"
printf 'sample\n' >"$srv/rel/s.txt"
printf 'archive package\n' >"$srv/rel/pkg.zip"
sha_a="$(sha256_of "$srv/rel/a.htm")"
sha_b="$(sha256_of "$srv/rel/b.htm")"
sha_s="$(sha256_of "$srv/rel/s.txt")"
sha_p="$(sha256_of "$srv/rel/pkg.zip")"
line() { printf '%s\t%s\t%s\t%s\t%s\n' "$1" "$2" "$3" "$4" "${5:-test fixture}"; }
fresh() { rm -rf "$tmp/data"; export GDV_DATA="$tmp/data"; mkdir -p "$GDV_DATA"; }

# 1. a fresh fetch downloads every entry to its target; comments and blank lines are ignored
{
  echo "# comment"
  echo
  line "file://$srv/rel/a.htm" "$sha_a" source/rel2023/a.htm record-page
  line "file://$srv/rel/b.htm" "$sha_b" source/rel2023/b.htm appendix
  line "file://$srv/rel/s.txt" "$sha_s" source/s.txt sample
} >"$tmp/m1.tsv"
export GDV_SOURCES="$tmp/m1.tsv"
fresh
out="$(catalog_fetch 2>&1)" && ok || fail "fresh fetch should succeed: $out"
equal fresh-a "page one" "$(cat "$GDV_DATA/source/rel2023/a.htm")"
equal fresh-b "page two" "$(cat "$GDV_DATA/source/rel2023/b.htm")"
equal fresh-s "sample" "$(cat "$GDV_DATA/source/s.txt")"
[ -z "$(find "$GDV_DATA" -name '*.part')" ] && ok || fail "a .part file is left behind"
succeeds fresh-present catalog_present

# 2. a second run needs no network: present and correct files are skipped
mv "$srv" "$srv.away"
succeeds again-offline catalog_fetch
mv "$srv.away" "$srv"

# 3. catalog_present is false while a mandatory file is missing, and ignores a missing counter-check file
rm "$GDV_DATA/source/s.txt"
fails missing-mandatory catalog_present
{
  line "file://$srv/rel/a.htm" "$sha_a" source/rel2023/a.htm record-page
  line "file://$srv/rel/pkg.zip" "$sha_p" source/pkg.zip counter-check
} >"$tmp/m2.tsv"
GDV_SOURCES="$tmp/m2.tsv" succeeds missing-optional catalog_present

# 4. a page that changed on the server is reported with file and both hashes, is not installed, and the rest goes on
fresh
printf 'page one, new edition\n' >"$srv/rel/a2.htm"
new_a="$(sha256_of "$srv/rel/a2.htm")"
{
  line "file://$srv/rel/a2.htm" "$sha_a" source/rel2023/a.htm record-page
  line "file://$srv/rel/b.htm" "$sha_b" source/rel2023/b.htm appendix
} >"$tmp/m3.tsv"
rc=0; out="$(GDV_SOURCES="$tmp/m3.tsv" catalog_fetch 2>&1)" || rc=$?
equal changed-rc 1 "$rc"
contains changed-file "$out" "source/rel2023/a.htm"
contains changed-old "$out" "$sha_a"
contains changed-new "$out" "$new_a"
[ ! -e "$GDV_DATA/source/rel2023/a.htm" ] && ok || fail "changed page was installed"
[ -e "$GDV_DATA/source/rel2023/a.htm.new" ] && ok || fail "changed page is not kept for comparison"
equal changed-rest "page two" "$(cat "$GDV_DATA/source/rel2023/b.htm")"

# 4b. the next run reports the kept .new file again without any request; a regenerated manifest accepts it
mkdir -p "$tmp/bin"
cat >"$tmp/bin/curl" <<EOS
#!/usr/bin/env bash
echo "\$*" >>"$tmp/curl.log"
exec "$(command -v curl)" "\$@"
EOS
chmod +x "$tmp/bin/curl"
: >"$tmp/curl.log"
rc=0; out="$(PATH="$tmp/bin:$PATH" GDV_SOURCES="$tmp/m3.tsv" catalog_fetch 2>&1)" || rc=$?
equal changed-again-rc 1 "$rc"
contains changed-again-file "$out" "source/rel2023/a.htm"
contains changed-again-new "$out" "$new_a"
equal changed-again-no-request "" "$(cat "$tmp/curl.log")"
line "file://$srv/rel/a2.htm" "$new_a" source/rel2023/a.htm record-page >"$tmp/m3b.tsv"
GDV_SOURCES="$tmp/m3b.tsv" succeeds changed-accepted catalog_fetch
equal changed-accepted-content "page one, new edition" "$(cat "$GDV_DATA/source/rel2023/a.htm")"
[ ! -e "$GDV_DATA/source/rel2023/a.htm.new" ] && ok || fail "accepted .new file is left behind"

# 5. a local file that differs from the manifest is never overwritten and is reported
fresh
mkdir -p "$GDV_DATA/source/rel2023"
printf 'edited by hand\n' >"$GDV_DATA/source/rel2023/a.htm"
rc=0; out="$(GDV_SOURCES="$tmp/m1.tsv" catalog_fetch 2>&1)" || rc=$?
equal local-rc 1 "$rc"
contains local-file "$out" "source/rel2023/a.htm"
contains local-want "$out" "$sha_a"
contains local-got "$out" "$(sha256_of "$GDV_DATA/source/rel2023/a.htm")"
equal local-kept "edited by hand" "$(cat "$GDV_DATA/source/rel2023/a.htm")"

# 6. resume: an interrupted download continues from the .part file (curl -C -), also with a bad prefix there is a clean retry
line "file://$srv/rel/a.htm" "$sha_a" source/rel2023/a.htm record-page >"$tmp/m4.tsv"
fresh
mkdir -p "$GDV_DATA/source/rel2023"
printf 'page ' >"$GDV_DATA/source/rel2023/a.htm.part"
: >"$tmp/curl.log"
PATH="$tmp/bin:$PATH" GDV_SOURCES="$tmp/m4.tsv" succeeds resume-ok catalog_fetch
equal resume-content "page one" "$(cat "$GDV_DATA/source/rel2023/a.htm")"
contains resume-flag "$(cat "$tmp/curl.log")" "-C -"
fresh
mkdir -p "$GDV_DATA/source/rel2023"
printf 'garbage' >"$GDV_DATA/source/rel2023/a.htm.part"
PATH="$tmp/bin:$PATH" GDV_SOURCES="$tmp/m4.tsv" succeeds resume-bad-prefix catalog_fetch
equal resume-bad-content "page one" "$(cat "$GDV_DATA/source/rel2023/a.htm")"

# 7. a failed download is reported by name, leaves no target, and the other entries are still fetched
fresh
{
  line "file://$srv/rel/gone.htm" "$sha_a" source/rel2023/gone.htm record-page
  line "file://$srv/rel/b.htm" "$sha_b" source/rel2023/b.htm appendix
} >"$tmp/m5.tsv"
rc=0; out="$(GDV_SOURCES="$tmp/m5.tsv" catalog_fetch 2>&1)" || rc=$?
equal failed-rc 1 "$rc"
contains failed-name "$out" "source/rel2023/gone.htm"
[ ! -e "$GDV_DATA/source/rel2023/gone.htm" ] && ok || fail "failed download left a target"
equal failed-rest "page two" "$(cat "$GDV_DATA/source/rel2023/b.htm")"

# 8. a counter-check entry that cannot be fetched is only a warning
fresh
line "file://$srv/rel/gone.zip" "$sha_p" source/pkg.zip counter-check >"$tmp/m6.tsv"
rc=0; out="$(GDV_SOURCES="$tmp/m6.tsv" catalog_fetch 2>&1)" || rc=$?
equal optional-rc 0 "$rc"
contains optional-warn "$out" "source/pkg.zip"

# 8b. the kinds of files outside the official description are all optional like the counter-checks: a foreign file that vanishes
# is reported, but it must neither stop `check` nor make catalog_present false (that would switch GDV_REQUIRE off and let every real
# test skip instead of fail); the cache-backed test of the third-party files fails by itself, with GDV_REQUIRE=1, for the missing one
fresh
{
  line "file://$srv/rel/s.txt" "$sha_s" extern/x/s.txt third-party
  line "file://$srv/rel/pkg.zip" "$sha_p" extern/insurers/p.zip insurer-doc
  line "file://$srv/rel/b.htm" "$sha_b" extern/names/b.txt names
  line "file://$srv/rel/pkg.zip" "$sha_p" tools/x/t.jar tool
} >"$tmp/m7.tsv"
rc=0; out="$(GDV_SOURCES="$tmp/m7.tsv" catalog_fetch 2>&1)" || rc=$?
equal extern-kinds-rc 0 "$rc"
equal extern-kinds-third-party "sample" "$(cat "$GDV_DATA/extern/x/s.txt")"
equal extern-kinds-insurer "archive package" "$(cat "$GDV_DATA/extern/insurers/p.zip")"
equal extern-kinds-tool "archive package" "$(cat "$GDV_DATA/tools/x/t.jar")"
GDV_SOURCES="$tmp/m7.tsv" succeeds extern-kinds-present catalog_present
rm "$GDV_DATA/extern/insurers/p.zip" "$GDV_DATA/extern/names/b.txt" "$GDV_DATA/tools/x/t.jar"
GDV_SOURCES="$tmp/m7.tsv" succeeds extern-optional-missing-still-present catalog_present
rm "$GDV_DATA/extern/x/s.txt"
GDV_SOURCES="$tmp/m7.tsv" succeeds extern-third-party-missing-still-present catalog_present
# an official file still counts: with one missing the catalog is not present
{ cat "$tmp/m7.tsv"; line "file://$srv/rel/a.htm" "$sha_a" source/rel2023/a.htm record-page; } >"$tmp/m7b.tsv"
GDV_SOURCES="$tmp/m7b.tsv" fails extern-official-missing-not-present catalog_present
# a third-party file that cannot be fetched is reported and the run goes on; so is a vanished insurer document
{
  line "file://$srv/rel/gone.txt" "$sha_s" extern/x/gone.txt third-party
  line "file://$srv/rel/gone.zip" "$sha_p" extern/insurers/gone.zip insurer-doc
} >"$tmp/m8.tsv"
fresh
rc=0; out="$(GDV_SOURCES="$tmp/m8.tsv" catalog_fetch 2>&1)" || rc=$?
equal third-party-failed-rc 0 "$rc"
contains third-party-failed-name "$out" "extern/x/gone.txt"
contains third-party-failed-optional "$out" "extern/insurers/gone.zip (insurer-doc, optional) is not available"
contains third-party-failed-optional-kind "$out" "extern/x/gone.txt (third-party, optional) is not available"
fresh
line "file://$srv/rel/gone.zip" "$sha_p" extern/insurers/gone.zip insurer-doc >"$tmp/m9.tsv"
rc=0; out="$(GDV_SOURCES="$tmp/m9.tsv" catalog_fetch 2>&1)" || rc=$?
equal insurer-doc-vanished-rc 0 "$rc"
# the offline check treats them the same way
rc=0; out="$(GDV_OFFLINE=1 GDV_SOURCES="$tmp/m9.tsv" catalog_fetch 2>&1)" || rc=$?
equal insurer-doc-offline-rc 0 "$rc"
line "file://$srv/rel/gone.txt" "$sha_s" extern/x/gone.txt third-party >"$tmp/m10.tsv"
rc=0; out="$(GDV_OFFLINE=1 GDV_SOURCES="$tmp/m10.tsv" catalog_fetch 2>&1)" || rc=$?
equal third-party-offline-rc 0 "$rc"
contains third-party-offline-names "$out" "extern/x/gone.txt (third-party, optional) is not available"

# 9. malformed manifests are refused before anything is downloaded
fresh
bad() { # bad <name> <manifest line>
  printf '%b\n' "$2" >"$tmp/bad.tsv"
  rc=0; out="$(GDV_SOURCES="$tmp/bad.tsv" catalog_fetch 2>&1)" || rc=$?
  equal "$1-rc" 1 "$rc"
  contains "$1-msg" "$out" "line 1"
}
bad path-dotdot "file://$srv/rel/a.htm\t$sha_a\tsource/../../x\trecord-page\tlic"
bad path-absolute "file://$srv/rel/a.htm\t$sha_a\t/etc/x\trecord-page\tlic"
bad path-dotdot-start "file://$srv/rel/a.htm\t$sha_a\t../x\trecord-page\tlic"
bad hash-short "file://$srv/rel/a.htm\tabc\tsource/x\trecord-page\tlic"
bad too-few-fields "file://$srv/rel/a.htm\t$sha_a\tsource/x"
bad path-dot "file://$srv/rel/a.htm\t$sha_a\t.\trecord-page\tlic"
bad path-dot-slash "file://$srv/rel/a.htm\t$sha_a\t./x\trecord-page\tlic"
bad path-dot-inside "file://$srv/rel/a.htm\t$sha_a\tsource/./x\trecord-page\tlic"
bad path-empty-part "file://$srv/rel/a.htm\t$sha_a\tsource//x\trecord-page\tlic"
GDV_FETCH_URL_PATTERN='https://*' bad url-not-https "file://$srv/rel/a.htm\t$sha_a\tsource/x\trecord-page\tlic"
GDV_FETCH_URL_PATTERN='https://*' bad url-option "-oevil\t$sha_a\tsource/x\trecord-page\tlic"
bad kind-unknown "file://$srv/rel/a.htm\t$sha_a\tsource/x\tmystery\tlic"
[ -z "$(find "$GDV_DATA" -type f)" ] && ok || fail "malformed manifest still downloaded something"
{
  line "file://$srv/rel/a.htm" "$sha_a" source/x record-page
  line "file://$srv/rel/b.htm" "$sha_b" source/x record-page
} >"$tmp/dup.tsv"
rc=0; out="$(GDV_SOURCES="$tmp/dup.tsv" catalog_fetch 2>&1)" || rc=$?
equal duplicate-target-rc 1 "$rc"
contains duplicate-target-msg "$out" "twice"

# 10. politeness: a pause only before a network request, never for files that are already there (`sleep` is a stub that
# logs its argument, so the test neither waits nor depends on the clock)
fresh
export GDV_FETCH_DELAY=1
mkdir -p "$tmp/sleepbin"
printf '#!/usr/bin/env bash\necho "$*" >>"%s/sleep.log"\n' "$tmp" >"$tmp/sleepbin/sleep"
chmod +x "$tmp/sleepbin/sleep"
{
  line "file://$srv/rel/a.htm" "$sha_a" source/rel2023/a.htm record-page
  line "file://$srv/rel/b.htm" "$sha_b" source/rel2023/b.htm appendix
} >"$tmp/m7.tsv"
: >"$tmp/sleep.log"
PATH="$tmp/sleepbin:$PATH" GDV_SOURCES="$tmp/m7.tsv" catalog_fetch >/dev/null 2>&1
equal pause-between-two-downloads "1" "$(cat "$tmp/sleep.log")"
: >"$tmp/sleep.log"
PATH="$tmp/sleepbin:$PATH" GDV_SOURCES="$tmp/m7.tsv" catalog_fetch >/dev/null 2>&1
equal no-pause-without-download "" "$(cat "$tmp/sleep.log")"
export GDV_FETCH_DELAY=0

# 10b. too large a download is refused
fresh
rc=0; out="$(GDV_FETCH_MAXSIZE=5 GDV_SOURCES="$tmp/m4.tsv" catalog_fetch 2>&1)" || rc=$?
equal maxsize-rc 1 "$rc"
[ ! -e "$GDV_DATA/source/rel2023/a.htm" ] && ok || fail "file above the size limit was installed"

# 10c. without a network the run gives up after three failures in a row instead of timing out on every entry
fresh
for i in 1 2 3 4; do line "file://$srv/rel/gone$i.htm" "$sha_a" "source/rel2023/gone$i.htm" record-page; done >"$tmp/m9.tsv"
rc=0; out="$(GDV_SOURCES="$tmp/m9.tsv" catalog_fetch 2>&1)" || rc=$?
equal offline-rc 1 "$rc"
contains offline-third "$out" "gone3.htm"
case "$out" in *gone4.htm*) fail "offline-stop: fourth entry was tried" ;; *) ok ;; esac
contains offline-msg "$out" "giving up"

# 10d. successes and CHANGED entries interrupt the failure streak: fail, fail, ok, fail, fail, ok is no "offline"
fresh
{
  line "file://$srv/rel/gone1.htm" "$sha_a" source/rel2023/gone1.htm record-page
  line "file://$srv/rel/gone2.htm" "$sha_a" source/rel2023/gone2.htm record-page
  line "file://$srv/rel/b.htm" "$sha_b" source/rel2023/b.htm appendix
  line "file://$srv/rel/gone3.htm" "$sha_a" source/rel2023/gone3.htm record-page
  line "file://$srv/rel/gone4.htm" "$sha_a" source/rel2023/gone4.htm record-page
  line "file://$srv/rel/a.htm" "$sha_a" source/rel2023/a.htm record-page
} >"$tmp/m15.tsv"
rc=0; out="$(GDV_SOURCES="$tmp/m15.tsv" catalog_fetch 2>&1)" || rc=$?
equal streak-rc 1 "$rc"
equal streak-continues "page one" "$(cat "$GDV_DATA/source/rel2023/a.htm")"
fresh
mkdir -p "$GDV_DATA/source/rel2023"; printf 'edited\n' >"$GDV_DATA/source/rel2023/b.htm"
{
  line "file://$srv/rel/gone1.htm" "$sha_a" source/rel2023/gone1.htm record-page
  line "file://$srv/rel/gone2.htm" "$sha_a" source/rel2023/gone2.htm record-page
  line "file://$srv/rel/b.htm" "$sha_b" source/rel2023/b.htm appendix
  line "file://$srv/rel/gone3.htm" "$sha_a" source/rel2023/gone3.htm record-page
  line "file://$srv/rel/gone4.htm" "$sha_a" source/rel2023/gone4.htm record-page
  line "file://$srv/rel/a.htm" "$sha_a" source/rel2023/a.htm record-page
} >"$tmp/m16.tsv"
rc=0; out="$(GDV_SOURCES="$tmp/m16.tsv" catalog_fetch 2>&1)" || rc=$?
equal changed-streak-continues "page one" "$(cat "$GDV_DATA/source/rel2023/a.htm")"

# 10e. a file that differs from the manifest is not "present"
fresh
GDV_SOURCES="$tmp/m4.tsv" catalog_fetch >/dev/null 2>&1
GDV_SOURCES="$tmp/m4.tsv" succeeds present-right catalog_present
printf 'edited\n' >"$GDV_DATA/source/rel2023/a.htm"
GDV_SOURCES="$tmp/m4.tsv" fails present-changed catalog_present

# 10f. GDV_OFFLINE=1: nothing is downloaded, whatever is missing (tests of "cache missing" and `./dev.sh test` on a fresh
# clone must not start a download); files that are there with the manifest's hash still count
fresh
: >"$tmp/curl.log"
rc=0; out="$(PATH="$tmp/bin:$PATH" GDV_OFFLINE=1 GDV_SOURCES="$tmp/m4.tsv" catalog_fetch 2>&1)" || rc=$?
equal offline-switch-missing-rc 1 "$rc"
equal offline-switch-missing-no-request "" "$(cat "$tmp/curl.log")"
contains offline-switch-missing-names "$out" "source/rel2023/a.htm"
contains offline-switch-missing-says "$out" "GDV_OFFLINE=1"
[ ! -e "$GDV_DATA/source/rel2023/a.htm" ] && ok || fail "GDV_OFFLINE=1 downloaded a file"
GDV_SOURCES="$tmp/m4.tsv" catalog_fetch >/dev/null 2>&1
: >"$tmp/curl.log"
rc=0; out="$(PATH="$tmp/bin:$PATH" GDV_OFFLINE=1 GDV_SOURCES="$tmp/m4.tsv" catalog_fetch 2>&1)" || rc=$?
equal offline-switch-complete-rc 0 "$rc"
equal offline-switch-complete-no-request "" "$(cat "$tmp/curl.log")"
printf 'edited\n' >"$GDV_DATA/source/rel2023/a.htm"
rc=0; out="$(PATH="$tmp/bin:$PATH" GDV_OFFLINE=1 GDV_SOURCES="$tmp/m4.tsv" catalog_fetch 2>&1)" || rc=$?
equal offline-switch-changed-rc 1 "$rc"
contains offline-switch-changed-names "$out" "source/rel2023/a.htm"
equal offline-switch-changed-kept "edited" "$(cat "$GDV_DATA/source/rel2023/a.htm")"
equal offline-switch-changed-no-request "" "$(cat "$tmp/curl.log")"
# a missing optional counter-check file is only a note
{
  line "file://$srv/rel/a.htm" "$sha_a" source/rel2023/a.htm record-page
  line "file://$srv/rel/pkg.zip" "$sha_p" source/pkg.zip counter-check
} >"$tmp/m17.tsv"
fresh
GDV_SOURCES="$tmp/m17.tsv" catalog_fetch >/dev/null 2>&1; rm "$GDV_DATA/source/pkg.zip"
rc=0; GDV_OFFLINE=1 GDV_SOURCES="$tmp/m17.tsv" catalog_fetch >/dev/null 2>&1 || rc=$?
equal offline-switch-optional-rc 0 "$rc"
# any other value of the switch downloads as usual
rc=0; GDV_OFFLINE=0 GDV_SOURCES="$tmp/m17.tsv" catalog_fetch >/dev/null 2>&1 || rc=$?
equal offline-switch-off-rc 0 "$rc"
[ -s "$GDV_DATA/source/pkg.zip" ] && ok || fail "GDV_OFFLINE=0 did not download"

# 11. the committed manifest: well-formed, https only, safe unique targets, hashes of 64 hex digits
manifest="$here/../sources.tsv"
if [ -f "$manifest" ]; then
  bad_lines="$(awk -F'\t' '
    /^#/ || /^$/ { next }
    NF != 5 || $1 !~ /^https:\/\/[^ ]+$/ || $2 !~ /^[0-9a-f]{64}$/ || $3 ~ /^\// || $3 ~ /(^|\/)\.\.(\/|$)/ || seen[$3]++ { print NR ": " $0 }
  ' "$manifest")"
  equal manifest-shape "" "$bad_lines"
  n="$(grep -vc '^#' "$manifest" || true)"
  [ "$n" -ge 200 ] && ok || fail "manifest has only $n entries"
  # every kind a file outside the official description can have is in it, and such a file lies below extern/ (the folder the tests
  # read the third-party files from) and has a license note that says what may be done with it
  for k in third-party insurer-doc; do
    n="$(awk -F'\t' -v k="$k" '$4 == k' "$manifest" | wc -l | tr -d ' ')"
    [ "$n" -ge 30 ] && ok || fail "manifest has only $n entries of kind $k"
  done
  equal manifest-extern-targets "" "$(awk -F'\t' '($4 == "third-party" || $4 == "insurer-doc") && $3 !~ /^extern\// { print $3 }' "$manifest")"
  # every such file is "never commit" except exactly the reviewed copies below testdata/third_party/<source>/, whose rows say so (both ways)
  root="$here/../.."
  committed="$(cd "$root" && find testdata/third_party -type f ! -name LICENSE ! -name SOURCE 2>/dev/null | LC_ALL=C sort)"
  noted="$(awk -F'\t' '$4 == "third-party" && $5 ~ /committed below testdata\/third_party\// { print $3 "\t" $5 }' "$manifest" | LC_ALL=C sort)"
  equal manifest-committed-rows-match-folders "$committed" "$(printf '%s\n' "$noted" | while IFS="$CATALOG_TAB" read -r t n; do [ -n "$t" ] || continue; d="${n#*committed below }"; d="${d%% *}"; echo "$d$(basename "$t")"; done | LC_ALL=C sort)"
  for f in $committed; do
    h="$(sha256_of "$root/$f")"
    equal "manifest-committed-hash-$f" "1" "$(awk -F'\t' -v h="$h" '$4 == "third-party" && $2 == h' "$manifest" | wc -l | tr -d ' ')"
  done
  equal manifest-license-never-commit "" "$(awk -F'\t' '($4 == "third-party" || $4 == "insurer-doc") && $5 !~ /never commit/ && $5 !~ /committed below testdata\/third_party\// { print $3 }' "$manifest")"
  GDV_SOURCES="$manifest" succeeds manifest-valid catalog_check_manifest
else
  fail "scripts/sources.tsv is missing"
fi

# 12. HTTP behavior against a local server (python3 is required, a missing python3 is a failure)
if ! command -v python3 >/dev/null 2>&1; then fail "python3 is missing: the HTTP tests cannot run"; exit 1; fi
cat >"$tmp/server.py" <<'EOS'
import http.server, sys
root, log = sys.argv[2], sys.argv[3]
class H(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *a, **k):
        super().__init__(*a, directory=root, **k)
    def log_message(self, *a):
        pass
    def do_GET(self):
        with open(log, "a") as f:
            f.write(self.path + "\n")
        p = self.path
        if p.startswith("/500/"):
            self.send_error(500)
        elif p.startswith("/r416/"):
            if self.headers.get("Range"):
                self.send_error(416)
            else:
                self.send_response(200); self.send_header("Content-Length", "9"); self.end_headers(); self.wfile.write(b"page one\n")
        elif p.startswith("/redir/"):
            self.send_response(302); self.send_header("Location", "/rel/a.htm"); self.send_header("Content-Length", "0"); self.end_headers()
        elif p.startswith("/archive/") and "id_/" in p:
            self.send_response(302); self.send_header("Location", "/snap/" + p.split("id_/", 1)[1]); self.send_header("Content-Length", "0"); self.end_headers()
        else:
            super().do_GET()
http.server.ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
EOS
start_server() { # start_server <root> <log>: sets SERVER_PID and PORT
  PORT="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')"
  : >"$2"
  python3 "$tmp/server.py" "$PORT" "$1" "$2" &
  SERVER_PID=$!
  for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 0.3; done
}
mkdir -p "$tmp/web/rel" "$tmp/arch"
cp "$srv/rel/a.htm" "$tmp/web/rel/a.htm"
start_server "$tmp/web" "$tmp/web.log"
base="http://127.0.0.1:$PORT"
web_pid="$SERVER_PID"
export GDV_FETCH_PROTO='=http'
manifest_for() { # manifest_for <url> <file>: one record page, with the date the manifest was made
  { echo "# fetched: 20260101"; line "$1" "$sha_a" source/rel2023/a.htm record-page; } >"$2"
}

# archive server: its own process and log, so that "not asked" can be seen
mkdir -p "$tmp/archroot/snap/http:/127.0.0.1:$PORT/rel" "$tmp/archroot/snap/http:/127.0.0.1:$PORT/500"
start_server "$tmp/archroot" "$tmp/arch.log"
arch_pid="$SERVER_PID"
arch="http://127.0.0.1:$PORT"
export GDV_ARCHIVE_BASE="$arch/archive"
SERVER_PID="$web_pid $arch_pid"
T_CLEANUP='kill $SERVER_PID 2>/dev/null; rm -rf "$tmp"'

# original gone (404): the archive copy with the right content is used, the snapshot is asked for by the manifest's date,
# and a stale .part file of the original does not matter
manifest_for "$base/rel/missing.htm" "$tmp/m10.tsv"
cp "$srv/rel/a.htm" "$tmp/archroot/snap/http:/127.0.0.1:${base##*:}/rel/missing.htm"
fresh; mkdir -p "$GDV_DATA/source/rel2023"; printf 'stale' >"$GDV_DATA/source/rel2023/a.htm.part"
out="$(GDV_SOURCES="$tmp/m10.tsv" catalog_fetch 2>&1)" && ok || fail "archive fallback should succeed: $out"
equal archive-content "page one" "$(cat "$GDV_DATA/source/rel2023/a.htm")"
contains archive-note "$out" "web.archive.org"
contains archive-date "$(cat "$tmp/arch.log")" "/20260101id_/"
[ ! -e "$GDV_DATA/source/rel2023/a.htm.part" ] && ok || fail "stale .part left behind"

# original gone, archive copy differs: not accepted
printf 'something else\n' >"$tmp/archroot/snap/http:/127.0.0.1:${base##*:}/rel/missing.htm"
fresh
rc=0; GDV_SOURCES="$tmp/m10.tsv" catalog_fetch >/dev/null 2>&1 || rc=$?
equal archive-differs-rc 1 "$rc"
[ ! -e "$GDV_DATA/source/rel2023/a.htm" ] && ok || fail "differing archive copy was installed"

# original gone and not in the archive either: fails, nothing left behind
rm "$tmp/archroot/snap/http:/127.0.0.1:${base##*:}/rel/missing.htm"
fresh; mkdir -p "$GDV_DATA/source/rel2023"; printf 'stale' >"$GDV_DATA/source/rel2023/a.htm.part"
rc=0; GDV_SOURCES="$tmp/m10.tsv" catalog_fetch >/dev/null 2>&1 || rc=$?
equal archive-missing-rc 1 "$rc"
[ ! -e "$GDV_DATA/source/rel2023/a.htm.part" ] && ok || fail ".part left behind after 404"

# original answers 500 (not gone): the archive is not asked, although it has the right content
cp "$srv/rel/a.htm" "$tmp/archroot/snap/http:/127.0.0.1:${base##*:}/500/a.htm"
manifest_for "$base/500/a.htm" "$tmp/m11.tsv"
fresh; : >"$tmp/arch.log"
rc=0; GDV_SOURCES="$tmp/m11.tsv" catalog_fetch >/dev/null 2>&1 || rc=$?
equal server-error-rc 1 "$rc"
equal server-error-no-archive "" "$(cat "$tmp/arch.log")"
[ ! -e "$GDV_DATA/source/rel2023/a.htm" ] && ok || fail "file installed after a server error"

# a redirect is not followed (another scheme or host would escape the manifest), even to a URL with the right content
manifest_for "$base/redir/a.htm" "$tmp/m12.tsv"
fresh
rc=0; GDV_SOURCES="$tmp/m12.tsv" catalog_fetch >/dev/null 2>&1 || rc=$?
equal redirect-rc 1 "$rc"
[ ! -e "$GDV_DATA/source/rel2023/a.htm" ] && ok || fail "redirect target was installed"
[ ! -e "$GDV_DATA/source/rel2023/a.htm.new" ] && ok || fail "redirect body was kept as .new"

# the report names a redirect as MOVED with the place it points to, and an original that is gone everywhere as VANISHED, and the
# last line counts the changed, moved and vanished entries
rc=0; out="$(GDV_SOURCES="$tmp/m12.tsv" catalog_fetch 2>&1)" || rc=$?
contains moved-name "$out" "MOVED source/rel2023/a.htm"
contains moved-location "$out" "/rel/a.htm"
contains moved-summary "$out" "moved 1"
manifest_for "$base/rel/missing.htm" "$tmp/m13.tsv"
fresh
rc=0; out="$(GDV_ARCHIVE_BASE="http://127.0.0.1:1/none" GDV_SOURCES="$tmp/m13.tsv" catalog_fetch 2>&1)" || rc=$?
contains vanished-name "$out" "VANISHED source/rel2023/a.htm"
contains vanished-summary "$out" "vanished 1"
contains vanished-not-moved "$out" "moved 0"
manifest_for "$base/rel/a.htm" "$tmp/m14.tsv"
fresh
out="$(GDV_SOURCES="$tmp/m14.tsv" catalog_fetch 2>&1)"
contains clean-summary "$out" "changed 0, moved 0, vanished 0"

# 416 answer to the resume request: the .part file was already complete
manifest_for "$base/r416/a.htm" "$tmp/m13.tsv"
fresh; mkdir -p "$GDV_DATA/source/rel2023"; printf 'page one\n' >"$GDV_DATA/source/rel2023/a.htm.part"
GDV_SOURCES="$tmp/m13.tsv" succeeds range-416 catalog_fetch
equal range-416-content "page one" "$(cat "$GDV_DATA/source/rel2023/a.htm")"

# a server that ignores Range requests: the .part file is dropped and the file is fetched again in full
manifest_for "$base/rel/a.htm" "$tmp/m14.tsv"
fresh; mkdir -p "$GDV_DATA/source/rel2023"; printf 'page ' >"$GDV_DATA/source/rel2023/a.htm.part"
GDV_SOURCES="$tmp/m14.tsv" succeeds no-range-support catalog_fetch
equal no-range-content "page one" "$(cat "$GDV_DATA/source/rel2023/a.htm")"

# original unreachable: no fallback
kill "$web_pid"; wait "$web_pid" 2>/dev/null || true
fresh; : >"$tmp/arch.log"
rc=0; GDV_SOURCES="$tmp/m14.tsv" catalog_fetch >/dev/null 2>&1 || rc=$?
equal unreachable-rc 1 "$rc"
equal unreachable-no-archive "" "$(cat "$tmp/arch.log")"

# catalog_build: the catalog file is built into the data folder from the pages, compared with the version directory
# when it is there; `run` is stubbed to print what would be started
run() { printf '%s\n' "$*"; }
fresh
out="$(catalog_build)"
V="-versions $GDV_DATA/source/Versionsverzeichnis.pdf"
H="-html $GDV_DATA/source/rel2005 -html $GDV_DATA/source/rel2007 -html $GDV_DATA/source/rel2009 -html $GDV_DATA/source/rel2013 -html $GDV_DATA/source/rel2015 -html $GDV_DATA/source/rel2018 -html $GDV_DATA/source/rel2023"
equal build-pages-only "go run ./internal/cmd/gdvcatalog -to $GDV_DATA/catalog.gdv $H" "$out"
contains build-no-directory-says "$(catalog_build 2>&1 >/dev/null)" "no version directory"
equal build-without-statements-silent "no version directory in the cache, so no comparison of the versions (./dev.sh catalog).
no statement pages in the cache, so the catalog has no record types 3001 to 3999 (./dev.sh catalog)." "$(catalog_build 2>&1 >/dev/null | sed 's/^catalog-build: //')"
mkdir -p "$GDV_DATA/source"
printf 'pdf\n' >"$GDV_DATA/source/Versionsverzeichnis.pdf"
equal build-with-directory "go run ./internal/cmd/gdvcatalog -to $GDV_DATA/catalog.gdv $H $V" "$(catalog_build)"

# the statements: with their pages in the cache the catalog gets them (-statement)
S="-statement $GDV_DATA/source/vmabrech/rel2005"
mkdir -p "$GDV_DATA/source/vmabrech/rel2005"; printf "index\n" >"$GDV_DATA/source/vmabrech/rel2005/samenue.html"
equal build-with-statement-pages "go run ./internal/cmd/gdvcatalog -to $GDV_DATA/catalog.gdv $H $V $S" "$(catalog_build 2>/dev/null)"
# catalog_gen: the same build, with the Go output into a directory of its own (default below the data folder), dated
rm -rf "$GDV_DATA/source/vmabrech"
mkdir -p "$GDV_DATA/source/vmabrech/rel2005"; : >"$GDV_DATA/source/vmabrech/rel2005/samenue.html"
gen_out="$(GDV_GEN_DATE=2026-01-02 catalog_gen 2>/dev/null)"
contains gen-writes-go "$gen_out" "-go-dir $GDV_DATA/catalog-gen/go -go-date 2026-01-02"
contains gen-leaves-the-catalog-file "$gen_out" "-to $GDV_DATA/catalog-gen/catalog.gdv"
equal gen-folder-made "yes" "$([ -d "$GDV_DATA/catalog-gen/go" ] && echo yes || echo no)"
contains gen-own-dir "$(GDV_GEN_DATE=2026-01-02 catalog_gen "$tmp/elsewhere" 2>/dev/null)" "-go-dir $tmp/elsewhere "
equal build-unchanged-by-gen "go run ./internal/cmd/gdvcatalog -to $GDV_DATA/catalog.gdv" "$(catalog_build 2>/dev/null | sed 's/ -html.*//; s/ -versions.*//')"
rm -rf "$GDV_DATA/source/vmabrech"
contains build-no-statements-says "$(catalog_build 2>&1 >/dev/null)" "no statement pages"
