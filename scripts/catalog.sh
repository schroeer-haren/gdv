#!/usr/bin/env bash
# Downloads the official GDV sources listed in scripts/sources.tsv into the data folder (${GDV_DATA}), never into the repo.
# Sourced by dev.sh; needs sha256_of from scripts/install.sh. Tests: scripts/test/catalog_test.sh.
#
# Manifest (tab separated, `#` starts a comment): url, sha256, target below ${GDV_DATA}, kind, license note.
# Kinds: index, record-page, appendix and sample (mandatory: the official description and the official sample files) and
# counter-check, third-party, insurer-doc, names and tool (optional: a failure is only a warning, reported by name; the version
# directory and the handbooks as counter-checks, test files of other projects, insurer interface documents, public name lists, the released jars of gdv.xport for the differential test). A foreign file that vanishes must not stop `check` or
# switch GDV_REQUIRE off for every real test; the test of the third-party files fails for it on its own. Links and hashes only: nothing of it is committed.
#
# Environment (for tests and special cases): GDV_SOURCES (manifest), GDV_FETCH_DELAY (seconds between two requests,
# default 0.3), GDV_FETCH_PROTO (curl --proto, default =https), GDV_FETCH_MAXTIME (seconds per file, default 900),
# GDV_ARCHIVE_BASE (default https://web.archive.org/web), GDV_FETCH_MAXSIZE (default 100M),
# GDV_FETCH_URL_PATTERN (default https://*: what the manifest may contain; tests allow more), GDV_OFFLINE (1: never download, only
# check what is there; a test of a missing cache and a first `./dev.sh test` use it).
# The archive is asked for the snapshot closest to the date in the manifest line "# fetched: YYYYMMDD".

CATALOG_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
CATALOG_TAB="$(printf '\t')"
# The kinds a manifest may use, and the ones whose absence is only a warning.
CATALOG_KINDS="index record-page appendix sample third-party counter-check insurer-doc names tool"
CATALOG_OPTIONAL_KINDS="counter-check third-party insurer-doc names tool"

# catalog_in_list <word> <list>: is the word one of the blank separated words of the list? (whole words: "sample third-party" is none)
catalog_in_list() { local w; for w in $2; do [ "$w" = "$1" ] && return 0; done; return 1; }

# catalog_optional <kind>: is a failure of this kind only a warning?
catalog_optional() { catalog_in_list "$1" "$CATALOG_OPTIONAL_KINDS"; }

catalog_manifest() { printf '%s' "${GDV_SOURCES:-$CATALOG_DIR/sources.tsv}"; }
# catalog_check_manifest [file]: every line well-formed, targets safe and unique (the manifest of the downloader, or the file given).
# Prints "<manifest> line n: reason" and returns 1.
catalog_check_manifest() {
  local manifest n=0 url sha target kind lic rc=0 seen=$'\n'
  manifest="${1:-$(catalog_manifest)}"
  [ -f "$manifest" ] || { echo "Manifest $manifest is missing." >&2; return 1; }
  while IFS="$CATALOG_TAB" read -r url sha target kind lic || [ -n "$url" ]; do
    n=$((n + 1))
    case "$url" in '' | '#'*) continue ;; esac
    # shellcheck disable=SC2254 # the pattern is meant to expand
    case "$url" in ${GDV_FETCH_URL_PATTERN:-https://*}) ;; *) echo "$manifest line $n: url must match ${GDV_FETCH_URL_PATTERN:-https://*}." >&2; rc=1; continue ;; esac
    if [ -z "$lic" ]; then echo "$manifest line $n: five fields expected (url, sha256, target, kind, license)." >&2; rc=1; continue; fi
    case "$sha" in *[!0-9a-f]* | '') echo "$manifest line $n: sha256 is not hex." >&2; rc=1; continue ;; esac
    [ "${#sha}" = 64 ] || { echo "$manifest line $n: sha256 must have 64 digits." >&2; rc=1; continue; }
    case "$target" in
      /* | . | .. | ./* | ../* | */. | */.. | */./* | */../* | *//*) echo "$manifest line $n: target $target must be relative and stay below the data folder." >&2; rc=1; continue ;;
    esac
    catalog_in_list "$kind" "$CATALOG_KINDS" || { echo "$manifest line $n: unknown kind $kind." >&2; rc=1; continue; }
    case "$seen" in *$'\n'"$target"$'\n'*) echo "$manifest line $n: target $target listed twice." >&2; rc=1; continue ;; esac
    seen="$seen$target"$'\n'
  done <"$manifest"
  return "$rc"
}

# catalog_pause: a short pause before every request but the first (one connection, polite rate)
CATALOG_REQUESTS=0
catalog_pause() {
  [ "$CATALOG_REQUESTS" = 0 ] || sleep "${GDV_FETCH_DELAY:-0.3}"
  CATALOG_REQUESTS=$((CATALOG_REQUESTS + 1))
}

# catalog_curl <url> <output> <resume 0|1> <follow 0|1>: one request, no retries; leaves the HTTP status in CATALOG_HTTP and, for a
# redirect, its target in CATALOG_REDIRECT.
# Redirects are an error (they could leave the manifest) except for the archive, which answers with one to the snapshot.
catalog_curl() {
  local url="$1" out="$2" resume="$3" follow="$4" rc=0 proto="${GDV_FETCH_PROTO:-=https}"
  local args=(-fsS --proto "$proto" --connect-timeout 20 --max-time "${GDV_FETCH_MAXTIME:-900}"
    --max-filesize "${GDV_FETCH_MAXSIZE:-100M}" -o "$out" -w '%{http_code} %{redirect_url}')
  [ "$resume" = 1 ] && args+=(-C -)
  [ "$follow" = 1 ] && args+=(-L --max-redirs 5 --proto-redir "$proto")
  CATALOG_HTTP="$(curl "${args[@]}" --url "$url" </dev/null)" || rc=$?
  CATALOG_REDIRECT="${CATALOG_HTTP#* }"
  CATALOG_HTTP="${CATALOG_HTTP%% *}"
  case "$CATALOG_HTTP" in 3??) rc=1 ;; esac
  return "$rc"
}

# catalog_download <url> <target-file> <resume> [follow]: into <target-file>.part; 0 = complete, 1 = failed, 2 = the original
# is gone (HTTP 404 or 410), 3 = the original moved (a redirect, not followed; CATALOG_REDIRECT says where). A failed download keeps
# the .part file so the next run continues there.
catalog_download() {
  local url="$1" dest="$2" resume="$3" follow="${4:-0}" rc=0
  catalog_pause
  catalog_curl "$url" "$dest.part" "$resume" "$follow" || rc=$?
  # 33: the server ignores byte ranges; start again in full (a single time)
  if [ "$rc" = 33 ] && [ "$resume" = 1 ]; then
    rm -f "$dest.part"; rc=0
    catalog_curl "$url" "$dest.part" 0 "$follow" || rc=$?
  fi
  # 416: the .part file was already complete
  if [ "$rc" = 22 ] && [ "$CATALOG_HTTP" = 416 ]; then rc=0; fi
  [ "$rc" = 0 ] && return 0
  case "$CATALOG_HTTP" in 404 | 410) rm -f "$dest.part"; return 2 ;; 3??) rm -f "$dest.part"; return 3 ;; esac
  return 1
}

# catalog_manifest_date: the day the manifest was made (YYYYMMDD), for the archive snapshot; today if it is not recorded
catalog_manifest_date() {
  local d
  d="$(sed -n 's/^# fetched: \([0-9]\{8\}\)$/\1/p' "$(catalog_manifest)" | head -n 1)"
  printf '%s' "${d:-$(date +%Y%m%d)}"
}

# What one run found out, for the last line of the report: entries whose file differs from the manifest, whose original answers with
# a redirect, and whose original is gone and not in the archive either.
CATALOG_N_CHANGED=0 CATALOG_N_MOVED=0 CATALOG_N_VANISHED=0

# catalog_get <url> <sha256> <target>: ensures the file; 0 = fine, 1 = failed, 2 = changed (differs from the manifest)
catalog_get() {
  local url="$1" want="$2" target="$3" dest got resume=0 rc=0 from="$3"
  dest="$GDV_DATA/$target"
  if [ -s "$dest" ]; then
    got="$(sha256_of "$dest")"
    [ "$got" = "$want" ] && return 0
    echo "CHANGED $target: the file in the data folder differs from the manifest (manifest $want, file $got); kept, not used." >&2
    CATALOG_N_CHANGED=$((CATALOG_N_CHANGED + 1))
    return 2
  fi
  if [ -e "$dest.new" ]; then
    # reported before: no request again until the manifest is regenerated or the .new file is deleted
    got="$(sha256_of "$dest.new")"
    if [ "$got" = "$want" ]; then mv -f "$dest.new" "$dest"; return 0; fi
    echo "CHANGED $target: the page on the server differed from the manifest (manifest $want, server $got); $target.new is kept. Regenerate the manifest (./dev.sh catalog-manifest) or delete $target.new to fetch again." >&2
    CATALOG_N_CHANGED=$((CATALOG_N_CHANGED + 1))
    return 2
  fi
  mkdir -p "$(dirname "$dest")" || return 1
  [ -s "$dest.part" ] && resume=1
  echo "Downloading $target ..."
  catalog_download "$url" "$dest" "$resume" || rc=$?
  if [ "$rc" = 2 ]; then
    echo "Gone: $url (HTTP $CATALOG_HTTP); trying web.archive.org ..." >&2
    from="web.archive.org"
    rc=0
    catalog_download "${GDV_ARCHIVE_BASE:-https://web.archive.org/web}/$(catalog_manifest_date)id_/$url" "$dest" 0 1 || rc=$?
  fi
  if [ "$rc" = 3 ]; then
    echo "MOVED $target: $url answers with a redirect to ${CATALOG_REDIRECT:-another place} (HTTP $CATALOG_HTTP); not followed. Look at the new place, then change the URL in the manifest." >&2
    CATALOG_N_MOVED=$((CATALOG_N_MOVED + 1))
    return 1
  fi
  if [ "$rc" != 0 ] && [ "$from" = "web.archive.org" ]; then
    echo "VANISHED $target: $url is gone (HTTP 404 or 410) and web.archive.org gave no copy (none there, or it could not be asked)." >&2
    CATALOG_N_VANISHED=$((CATALOG_N_VANISHED + 1))
    return 1
  fi
  if [ "$rc" != 0 ]; then
    echo "FAILED $target: download of $url failed." >&2
    return 1
  fi
  got="$(sha256_of "$dest.part")"
  if [ "$got" != "$want" ] && [ "$resume" = 1 ]; then
    # a wrong prefix in the .part file: one clean attempt
    rm -f "$dest.part"
    catalog_download "$url" "$dest" 0 || { echo "FAILED $target: download of $url failed." >&2; return 1; }
    got="$(sha256_of "$dest.part")"
  fi
  if [ "$got" != "$want" ]; then
    if [ "$from" = "web.archive.org" ]; then
      rm -f "$dest.part"
      echo "CHANGED $target: the web.archive.org copy differs from the manifest (manifest $want, copy $got); not used." >&2
      CATALOG_N_CHANGED=$((CATALOG_N_CHANGED + 1))
    else
      mv -f "$dest.part" "$dest.new"
      echo "CHANGED $target: the page on the server differs from the manifest (manifest $want, server $got); kept as $target.new, not used." >&2
      CATALOG_N_CHANGED=$((CATALOG_N_CHANGED + 1))
    fi
    return 2
  fi
  mv -f "$dest.part" "$dest"
}

# catalog_check_offline: GDV_OFFLINE=1, no request at all; 1 if a mandatory file is missing or differs from the manifest
catalog_check_offline() {
  local url sha target kind lic total=0 bad=0 warn=0
  while IFS="$CATALOG_TAB" read -r url sha target kind lic || [ -n "$url" ]; do
    case "$url" in '' | '#'*) continue ;; esac
    total=$((total + 1))
    if [ -s "$GDV_DATA/$target" ] && [ "$(sha256_of "$GDV_DATA/$target")" = "$sha" ]; then continue; fi
    if catalog_optional "$kind"; then
      echo "Note: $target ($kind, optional) is not available." >&2
      warn=$((warn + 1))
    elif [ -e "$GDV_DATA/$target" ]; then
      echo "CHANGED $target: the file in the data folder differs from the manifest; kept, not used." >&2
      bad=$((bad + 1))
    else
      echo "MISSING $target: not downloaded because GDV_OFFLINE=1." >&2
      bad=$((bad + 1))
    fi
  done <"$(catalog_manifest)"
  echo "catalog: GDV_OFFLINE=1, nothing downloaded; $total entries, $bad problems, $warn optional missing."
  [ "$bad" = 0 ]
}

# catalog_fetch: every entry of the manifest into ${GDV_DATA}; 1 if a mandatory file failed or changed.
# With GDV_OFFLINE=1 nothing is downloaded: the files are only checked.
catalog_fetch() {
  local url sha target kind lic rc=0 e=0 total=0 bad=0 warn=0 streak=0
  catalog_check_manifest || return 1
  if [ "${GDV_OFFLINE:-0}" = 1 ]; then catalog_check_offline; return; fi
  CATALOG_REQUESTS=0 CATALOG_N_CHANGED=0 CATALOG_N_MOVED=0 CATALOG_N_VANISHED=0
  while IFS="$CATALOG_TAB" read -r url sha target kind lic || [ -n "$url" ]; do
    case "$url" in '' | '#'*) continue ;; esac
    total=$((total + 1))
    e=0
    catalog_get "$url" "$sha" "$target" || e=$?
    [ "$e" = 1 ] && streak=$((streak + 1)) || streak=0
    [ "$e" = 0 ] && continue
    if catalog_optional "$kind"; then
      echo "Note: $target ($kind, optional) is not available." >&2
      warn=$((warn + 1))
    else
      bad=$((bad + 1)); rc=1
    fi
    if [ "$streak" -ge 3 ]; then
      echo "catalog: giving up after $streak failed downloads in a row (no network?); run ./dev.sh catalog again later." >&2
      break
    fi
  done <"$(catalog_manifest)"
  echo "catalog: $total entries, $bad problems, $warn optional missing; changed $CATALOG_N_CHANGED, moved $CATALOG_N_MOVED, vanished $CATALOG_N_VANISHED."
  return "$rc"
}

# catalog_present: are all mandatory files there, with the manifest's hash? (The mandatory catalog tests then run; see GDV_REQUIRE.)
catalog_present() {
  local url sha target kind lic
  [ -f "$(catalog_manifest)" ] || return 1
  while IFS="$CATALOG_TAB" read -r url sha target kind lic || [ -n "$url" ]; do
    case "$url" in '' | '#'*) continue ;; esac
    catalog_optional "$kind" && continue
    [ -s "$GDV_DATA/$target" ] && [ "$(sha256_of "$GDV_DATA/$target")" = "$sha" ] || return 1
  done <"$(catalog_manifest)"
  return 0
}

# catalog_build: builds the catalog file ${GDV_DATA}/catalog.gdv with the releases 2005, 2007, 2009, 2013, 2015, 2018 and 2023 and the broker statements from the pages of the cache
# (internal/cmd/gdvcatalog), compared with the version directory when it is there. Needs the pages: run catalog_fetch first. `run` is the throttle
# of dev.sh.
# catalog_build [extra gdvcatalog arguments]: CATALOG_BUILD_TO names another output file than ${GDV_DATA}/catalog.gdv.
CATALOG_BUILD_RELEASES="2005 2007 2009 2013 2015 2018 2023"
catalog_build() {
  local args=(-to "${CATALOG_BUILD_TO:-$GDV_DATA/catalog.gdv}") year
  for year in $CATALOG_BUILD_RELEASES; do
    args+=(-html "$GDV_DATA/source/rel$year")
  done
  # the version directory: compared and reported, never fatal; the PDF needs pdftotext (poppler)
  if [ -s "$GDV_DATA/source/Versionsverzeichnis.pdf" ]; then
    args+=(-versions "$GDV_DATA/source/Versionsverzeichnis.pdf")
  else
    echo "catalog-build: no version directory in the cache, so no comparison of the versions (./dev.sh catalog)." >&2
  fi
  # the broker statements (release 2005, 3001 to 3999) are a description of their own, added to the catalog
  if [ -s "$GDV_DATA/source/vmabrech/rel2005/samenue.html" ]; then
    args+=(-statement "$GDV_DATA/source/vmabrech/rel2005")
  else
    echo "catalog-build: no statement pages in the cache, so the catalog has no record types 3001 to 3999 (./dev.sh catalog)." >&2
  fi
  run go run ./internal/cmd/gdvcatalog "${args[@]}" ${1+"$@"}
}

# catalog_gen [dir]: writes the description as Go source (package catalog, data_*.go) into a directory that must be empty
# (default ${GDV_DATA}/catalog-gen/go, made if missing), dated today. The catalog file of the same build goes next to it.
# Once transferred, the code is maintained by hand: a new release is generated here, reviewed, and merged into catalog/ by hand.
catalog_gen() {
  local dir="${1:-$GDV_DATA/catalog-gen/go}"
  mkdir -p "$dir" || return 1
  CATALOG_BUILD_TO="$GDV_DATA/catalog-gen/catalog.gdv" catalog_build -go-dir "$dir" -go-date "${GDV_GEN_DATE:-$(date +%Y-%m-%d)}"
}
