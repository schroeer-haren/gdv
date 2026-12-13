#!/usr/bin/env bash
# The differential test against gdv.xport (`./dev.sh xport-diff`): runs the released library of gdv.xport on files and
# compares what it reads with what this library reads (internal/cmd/gdvxportdiff). Sourced by dev.sh; needs sha256_of (install.sh) and the
# manifest functions of catalog.sh. Tests: scripts/test/xport_test.sh.
#
# The jars are rows of kind `tool` of scripts/sources.tsv (pinned by SHA-256, fetched by `./dev.sh catalog` into
# ${GDV_DATA}/tools/gdv-xport). Without Java 17 or newer or without the jars the command says so and succeeds: it is no part of
# `check`. Output of gdv.xport (XML of real files) stays in ${GDV_DATA}/xport and is never committed; its error messages are
# never printed, because an exception of a parser may quote the bytes it choked on.
#
# Environment (for tests and special cases): GDV_XPORT_JAVA (the java command, default java), GDV_XPORT_TIMEOUT (seconds per file,
# default 120), GDV_XPORT_DIFF (the comparison command, default `go run ./internal/cmd/gdvxportdiff`).

XPORT_TOOL_DIR="tools/gdv-xport"
XPORT_MAIN="gdv.xport.Main"

# xport_tool_rows: "target sha" of every row of kind tool in the manifest
xport_tool_rows() {
  local url sha target kind
  while IFS="$CATALOG_TAB" read -r url sha target kind _ || [ -n "$url" ]; do
    case "$url" in '' | '#'*) continue ;; esac
    [ "$kind" = tool ] && printf '%s %s\n' "$target" "$sha"
  done <"$(catalog_manifest)"
  return 0
}

# xport_java_ok: Java 17 or newer is there (gdv.xport 7 needs it)
xport_java_ok() {
  local java="${GDV_XPORT_JAVA:-java}" v major
  command -v "$java" >/dev/null 2>&1 || return 1
  v="$("$java" -version 2>&1 </dev/null | sed -n 's/^[a-z ]*version "\([0-9]*\).*/\1/p' | head -n 1)"
  major="${v:-0}"
  [ "$major" -ge 17 ] 2>/dev/null
}

# xport_jars_ok: every jar of the manifest is in the data folder with the pinned hash (at least one is listed)
xport_jars_ok() {
  local target sha n=0
  while read -r target sha; do
    [ -s "$GDV_DATA/$target" ] && [ "$(sha256_of "$GDV_DATA/$target")" = "$sha" ] || return 1
    n=$((n + 1))
  done < <(xport_tool_rows)
  [ "$n" -gt 0 ]
}

# xport_run_one <file> <xml>: gdv.xport reads the file and writes the XML. If it failed or timed out there is no XML, but a file
# <xml>.fail with the class of the exception (its first token, characters of a class name only: the message may quote bytes of the file)
xport_run_one() {
  local file="$1" xml="$2" rc=0 class
  rm -f "$xml" "$xml.part" "$xml.fail" "$xml.err"
  perl -e 'alarm shift; exec @ARGV' "${GDV_XPORT_TIMEOUT:-120}" nice -n "${NICE:-10}" "${GDV_XPORT_JAVA:-java}" \
    -cp "$GDV_DATA/$XPORT_TOOL_DIR/*" "$XPORT_MAIN" -import "$file" -xml >"$xml.part" 2>"$xml.err" </dev/null || rc=$?
  if [ "$rc" = 0 ] && [ -s "$xml.part" ]; then
    mv -f "$xml.part" "$xml"
  else
    class="$(sed -n 's/^Exception in thread "[^"]*" \([A-Za-z0-9_.$]*\).*/\1/p' "$xml.err" | head -n 1)"
    [ "$rc" = 142 ] && class="timeout"
    printf '%s\n' "${class:-exit-$rc}" >"$xml.fail"
    rm -f "$xml.part"
  fi
  rm -f "$xml.err"
  return 0
}

# xport_files_fixtures: the invented fixtures
xport_files_fixtures() { find "$ROOT/testdata/fixtures" -type f ! -name MANIFEST | sort; }

# xport_files_foreign: the sample files and third-party files of the manifest that are in the cache (kinds sample and third-party)
xport_files_foreign() {
  local url sha target kind
  while IFS="$CATALOG_TAB" read -r url sha target kind _ || [ -n "$url" ]; do
    case "$url" in '' | '#'*) continue ;; esac
    case "$kind" in sample | third-party) [ -s "$GDV_DATA/$target" ] && printf '%s\n' "$GDV_DATA/$target" ;; esac
  done <"$(catalog_manifest)"
  return 0
}

# xport_compare <label> <outdir> <file>...: the files are cut into packages (gdv.xport reads one per file), one JVM per package, one
# after the other, then the comparison of the set
xport_compare() {
  local label="$1" out="$2" path key n=0 list diff
  shift 2
  # shellcheck disable=SC2206 # the command may be several words
  diff=(${GDV_XPORT_DIFF:-go run ./internal/cmd/gdvxportdiff})
  mkdir -p "$out/xml" "$out/neutral" "$out/pkg" || return 1
  list="$(mktemp "${TMPDIR:-/tmp}/gdv-xport.XXXXXX")" || return 1
  if ! "${diff[@]}" -split "$out/pkg" "$@" >"$list"; then rm -f "$list"; echo "xport-diff: the files could not be read." >&2; return 1; fi
  while IFS="$CATALOG_TAB" read -r path key; do
    xport_run_one "$path" "$out/xml/$key.xml"
    n=$((n + 1))
  done <"$list"
  rm -f "$list"
  echo "== $label: $# files, $n packages"
  "${diff[@]}" -xml "$out/xml" -neutral "$out/neutral" "$@"
}

# xport_diff [file...]: the files given, or the fixtures and then the foreign files
xport_diff() {
  local out="$GDV_DATA/xport/7.3.1" files=() foreign=() rc=0
  if ! xport_java_ok; then echo "xport-diff: skipped: no Java 17 or newer (install a JDK, or set GDV_XPORT_JAVA)."; return 0; fi
  if ! xport_jars_ok; then echo "xport-diff: skipped: the jars of gdv.xport are missing or differ from scripts/sources.tsv (./dev.sh catalog fetches them)."; return 0; fi
  if [ "$#" -gt 0 ]; then
    xport_compare "files" "$out" "$@" || rc=$?
    return "$rc"
  fi
  while IFS= read -r f; do files+=("$f"); done < <(xport_files_fixtures)
  while IFS= read -r f; do foreign+=("$f"); done < <(xport_files_foreign)
  [ "${#files[@]}" -gt 0 ] && { xport_compare "fixtures" "$out" "${files[@]}" || rc=$?; }
  if [ "${#foreign[@]}" -gt 0 ]; then xport_compare "sample and third-party files" "$out" "${foreign[@]}" || rc=$?
  else echo "xport-diff: no sample or third-party files in the cache (./dev.sh catalog)."; fi
  return "$rc"
}
