#!/usr/bin/env bash
# shellcheck disable=SC2015,SC2016 # A && B || C is intended; text in single quotes is intended
# Tests for scripts/xport.sh: when the differential test is skipped, how the JVM is run per package, what is left when it fails.
# A fake `java` and a fake comparison command stand in for the real ones, and no file of the real data folder is read.
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
# shellcheck source=scripts/install.sh
. "$here/../install.sh"
# shellcheck source=scripts/catalog.sh
. "$here/../catalog.sh"
# shellcheck source=scripts/xport.sh
. "$here/../xport.sh"

tmp="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/gdv-xporttest.XXXXXX")" && pwd)"
T_CLEANUP='rm -rf "$tmp"'
NICE=0
ROOT="$tmp/root"
export GDV_DATA="$tmp/data"
mkdir -p "$ROOT/testdata/fixtures" "$GDV_DATA/tools/gdv-xport" "$GDV_DATA/extern/x" "$tmp/bin"

# Two fixtures (one of them makes the fake java fail, the way gdv.xport fails on a record it cannot read), a MANIFEST that is no file to read
printf 'good file\n' >"$ROOT/testdata/fixtures/a.gdv"
printf 'FAIL this file\n' >"$ROOT/testdata/fixtures/b.gdv"
printf 'manifest\n' >"$ROOT/testdata/fixtures/MANIFEST"
printf 'third-party file\n' >"$GDV_DATA/extern/x/t.txt"
sum_a="$(sha256_of "$ROOT/testdata/fixtures/a.gdv")"

# The fake java: -version like the real one; otherwise it "reads" the file named after -import. Everything it was asked is logged.
cat >"$tmp/bin/java" <<'JAVA'
#!/usr/bin/env bash
if [ "$1" = -version ]; then echo "openjdk version \"${FAKE_JAVA_VERSION:-21.0.7}\" 2025-04-15" >&2; exit 0; fi
echo "$*" >>"$FAKE_LOG"
file=""
while [ "$#" -gt 0 ]; do case "$1" in -import) file="$2"; shift ;; esac; shift; done
if grep -q FAIL "$file"; then
  echo 'Exception in thread "main" gdv.xport.io.ImportException: line 3: number expected, but found: "SECRETVALUE"' >&2
  echo '<partial xml SECRETVALUE' ; exit 1
fi
if grep -q SLOW "$file"; then sleep 5; fi
if grep -q CRASH "$file"; then exit 3; fi
echo "<datenpaket><satz/></datenpaket>"
JAVA
chmod +x "$tmp/bin/java"
# The fake comparison: -split prints "<file>\t<sha256>.1" for every file; the comparison prints its arguments
cat >"$tmp/bin/diff" <<'DIFF'
#!/usr/bin/env bash
mode="$1"
shift 2
if [ "$mode" = -split ]; then
  for f in "$@"; do printf '%s\t%s.1\n' "$f" "$(shasum -a 256 "$f" | cut -d' ' -f1)"; done
else
  shift 2 # -neutral <dir>
  echo "COMPARE $#"
  for f in "$@"; do echo "COMPARED $(basename "$f")"; done
fi
DIFF
chmod +x "$tmp/bin/diff"
export FAKE_LOG="$tmp/java.log"
export GDV_XPORT_JAVA="$tmp/bin/java" GDV_XPORT_DIFF="$tmp/bin/diff" GDV_XPORT_TIMEOUT=60

jar="$GDV_DATA/tools/gdv-xport/lib.jar"
printf 'jar bytes\n' >"$jar"
manifest() { printf 'https://example.invalid/lib.jar\t%s\ttools/gdv-xport/lib.jar\ttool\tlicense\n' "$1"; }
manifest "$(sha256_of "$jar")" >"$tmp/ok.tsv"
{ cat "$tmp/ok.tsv"; printf 'https://example.invalid/t.txt\t%s\textern/x/t.txt\tthird-party\tlicense\n' "$(sha256_of "$GDV_DATA/extern/x/t.txt")"; } >"$tmp/sets.tsv"
out="$GDV_DATA/xport/7.3.1"

# 1. no java at all, and an old one: skipped, visibly, successfully, and nothing was run
export GDV_SOURCES="$tmp/sets.tsv"
rc=0; text="$(GDV_XPORT_JAVA="$tmp/bin/missing" xport_diff 2>&1)" || rc=$?
equal no-java-rc 0 "$rc"
contains no-java-skipped "$text" "skipped"
contains no-java-says-why "$text" "Java 17"
rc=0; text="$(FAKE_JAVA_VERSION=11.0.2 xport_diff 2>&1)" || rc=$?
equal old-java-rc 0 "$rc"
contains old-java-skipped "$text" "skipped"
equal nothing-run-without-java "no" "$([ -e "$FAKE_LOG" ] && echo yes || echo no)"

# 2. the jars are missing or differ from the manifest: skipped
GDV_SOURCES="$tmp/ok.tsv"
mv "$jar" "$jar.gone"
rc=0; text="$(GDV_SOURCES="$tmp/ok.tsv" xport_diff 2>&1)" || rc=$?
equal no-jar-rc 0 "$rc"
contains no-jar-skipped "$text" "skipped: the jars of gdv.xport are missing"
mv "$jar.gone" "$jar"
manifest "0000000000000000000000000000000000000000000000000000000000000000" >"$tmp/bad.tsv"
text="$(GDV_SOURCES="$tmp/bad.tsv" xport_diff 2>&1)"
contains wrong-hash-skipped "$text" "skipped: the jars"
: >"$tmp/empty.tsv"
text="$(GDV_SOURCES="$tmp/empty.tsv" xport_diff 2>&1)"
contains no-tool-row-skipped "$text" "skipped: the jars"
equal nothing-run-without-jars "no" "$([ -e "$FAKE_LOG" ] && echo yes || echo no)"

# 3. everything there: the fixtures and then the foreign files, one JVM per package, the XML under the key of the package
rc=0; text="$(GDV_SOURCES="$tmp/sets.tsv" xport_diff 2>&1)" || rc=$?
equal run-rc 0 "$rc"
contains run-fixtures "$text" "== fixtures: 2 files, 2 packages"
contains run-foreign "$text" "== sample and third-party files: 1 files, 1 packages"
contains run-compared "$text" "COMPARED a.gdv"
case "$text" in *COMPARED*MANIFEST*) fail "the fixture MANIFEST was compared" ;; *) ok ;; esac
equal java-runs-per-package 3 "$(wc -l <"$FAKE_LOG" | tr -d ' ')"
contains java-arguments "$(head -n 1 "$FAKE_LOG")" "gdv.xport.Main -import $ROOT/testdata/fixtures/a.gdv -xml"
contains java-classpath "$(head -n 1 "$FAKE_LOG")" "-cp $GDV_DATA/tools/gdv-xport/*"
succeeds xml-under-key test -s "$out/xml/$sum_a.1.xml"

# 4. a failure leaves no XML (partial output would pass for a package), only the class of the exception; no message is ever shown
equal failed-has-no-xml "no" "$([ -e "$out/xml/$(sha256_of "$ROOT/testdata/fixtures/b.gdv").1.xml" ] && echo yes || echo no)"
equal failed-class "gdv.xport.io.ImportException" "$(cat "$out/xml/$(sha256_of "$ROOT/testdata/fixtures/b.gdv").1.xml.fail")"
case "$text" in *SECRETVALUE*) fail "a message of gdv.xport got into the output" ;; *) ok ;; esac
equal no-error-file-left "" "$(find "$out" -name '*.err' -o -name '*.part' | tr -d '\n')"

# 5. a package that worked before and fails now loses its old XML; one that failed and works now loses its .fail
printf 'FAIL now\n' >"$tmp/c.gdv"
sum_c="$(sha256_of "$tmp/c.gdv")"
printf 'old xml\n' >"$out/xml/$sum_c.1.xml"
text="$(xport_diff "$tmp/c.gdv" 2>&1)"
equal old-xml-removed "no" "$([ -e "$out/xml/$sum_c.1.xml" ] && echo yes || echo no)"
equal fail-written "gdv.xport.io.ImportException" "$(cat "$out/xml/$sum_c.1.xml.fail")"
printf 'works now\n' >"$tmp/c.gdv"
sum_c="$(sha256_of "$tmp/c.gdv")"
printf 'stale\n' >"$out/xml/$sum_c.1.xml.fail"
text="$(xport_diff "$tmp/c.gdv" 2>&1)"
equal stale-fail-removed "no" "$([ -e "$out/xml/$sum_c.1.xml.fail" ] && echo yes || echo no)"
succeeds fresh-xml test -s "$out/xml/$sum_c.1.xml"
contains explicit-file-label "$text" "== files: 1 files, 1 packages"

# 6. a JVM that does not end is stopped; the class says so
printf 'SLOW file\n' >"$tmp/slow.gdv"
sum_s="$(sha256_of "$tmp/slow.gdv")"
GDV_XPORT_TIMEOUT=1 xport_diff "$tmp/slow.gdv" >/dev/null 2>&1
equal timeout-class "timeout" "$(cat "$out/xml/$sum_s.1.xml.fail" 2>/dev/null)"

# 7. a crash without an exception line is named by its exit status; a split that fails stops the run with a message
printf 'CRASH file\n' >"$tmp/crash.gdv"
sum_x="$(sha256_of "$tmp/crash.gdv")"
xport_diff "$tmp/crash.gdv" >/dev/null 2>&1
equal crash-class "exit-3" "$(cat "$out/xml/$sum_x.1.xml.fail" 2>/dev/null)"
printf '#!/usr/bin/env bash\nexit 7\n' >"$tmp/bin/diff-fails"
chmod +x "$tmp/bin/diff-fails"
rc=0; text="$(GDV_XPORT_DIFF="$tmp/bin/diff-fails" xport_diff "$tmp/c.gdv" 2>&1)" || rc=$?
equal split-fails-rc 1 "$rc"
contains split-fails-says-so "$text" "could not be read"
