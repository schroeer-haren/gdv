#!/usr/bin/env bash
# Lists of real-world German surnames and places for the check of the invented words (sourced by dev.sh; tests:
# scripts/test/names_test.sh). The lists are fetched once into ${GDV_DATA}/extern/names and never committed:
#   surnames.txt  the entries of the category "Nachname (Deutsch)" of de.wiktionary.org (MediaWiki API; texts CC BY-SA)
#   places.txt    the German labels of the municipalities of Germany in Wikidata (SPARQL; CC0)
# scripts/names-sources.tsv is a manifest like scripts/sources.tsv (url, sha256 of the snapshot, target below the data folder,
# kind names, license note); the url is the page the list comes from, the files are made by the queries below, since the
# sources have no file to download. They change over time, so a different hash is reported ("CHANGED") and the file is kept: the
# check against it is a test, not a gate. `./dev.sh catalog` fetches them after the files of scripts/sources.tsv.

NAMES_WIKTIONARY='https://de.wiktionary.org/w/api.php?action=query&list=categorymembers&cmtitle=Kategorie:Nachname_(Deutsch)&cmlimit=500&cmnamespace=0&format=json&utf8=1'
NAMES_SPARQL='https://query.wikidata.org/sparql'
NAMES_QUERY='SELECT DISTINCT ?l WHERE { ?i wdt:P31/wdt:P279* wd:Q262166; rdfs:label ?l. FILTER(LANG(?l)="de") } ORDER BY ?l'

# names_titles: the "title" values of a MediaWiki answer on stdin, one per line (titles that hold a quote are dropped).
names_titles() { grep -o '"title":"[^"\\]*"' | sed 's/^"title":"//; s/"$//'; }

# names_continue: the cmcontinue token of a MediaWiki answer on stdin, empty if there is no next page.
# grep finds nothing on the last page; that is no error (dev.sh runs with set -e and pipefail).
names_continue() { { grep -o '"cmcontinue":"[^"]*"' || true; } | head -n 1 | sed 's/^"cmcontinue":"//; s/"$//'; }

# names_sha256 <file>
names_sha256() { shasum -a 256 "$1" | cut -d' ' -f1; }

# names_verify <data folder> <manifest>: compares the files with the hashes of the manifest; prints "CHANGED <target>" for a file
# that differs and "MISSING <target>" for one that is not there. Returns 1 if any is.
names_verify() {
  local data="$1" manifest="$2" link hash target rc=0
  while IFS="$(printf '\t')" read -r link hash target _; do
    case "$link" in '' | '#'*) continue ;; esac
    if [ ! -f "$data/$target" ]; then echo "MISSING $target"; rc=1
    elif [ "$(names_sha256 "$data/$target")" != "$hash" ]; then echo "CHANGED $target (snapshot $hash)"; rc=1; fi
  done <"$manifest"
  return "$rc"
}

# names_fetch <data folder>: downloads what is missing into <data folder>/extern/names, one request at a time, politely.
names_fetch() {
  local data="$1" dir token page url tries ua="gdv-fixtures/1.0 (name check)"
  dir="$data/extern/names"
  [ "${GDV_OFFLINE:-0}" != 1 ] || { echo "names: GDV_OFFLINE=1, nothing is downloaded" >&2; return 0; }
  mkdir -p "$dir"
  if [ ! -f "$dir/places.txt" ]; then
    curl -fsS --proto =https -A "$ua" -G --data-urlencode "query=$NAMES_QUERY" -H 'Accept: text/csv' --url "$NAMES_SPARQL" </dev/null |
      tail -n +2 >"$dir/places.txt.part" && mv "$dir/places.txt.part" "$dir/places.txt" || return 1
  fi
  if [ ! -f "$dir/surnames.txt" ]; then
    # an aborted download goes on where it stopped: the token of the next page lies beside the part file
    token=""
    if [ -s "$dir/surnames.txt.part" ] && [ -s "$dir/surnames.txt.token" ]; then token="$(cat "$dir/surnames.txt.token")"
    else : >"$dir/surnames.txt.part"; fi
    while :; do
      url="$NAMES_WIKTIONARY"
      [ -z "$token" ] || url="$url&cmcontinue=$token"
      tries=0
      until page="$(curl -fsS --proto =https --retry 3 -A "$ua" --url "$url" </dev/null)"; do # 429 when asked too fast; --retry waits as long as Retry-After says
        tries=$((tries + 1))
        [ "$tries" -lt 6 ] || return 1
        sleep $((tries * 10))
      done
      printf '%s' "$page" | names_titles >>"$dir/surnames.txt.part"
      token="$(printf '%s' "$page" | names_continue)"
      [ -n "$token" ] || break
      printf '%s' "$token" >"$dir/surnames.txt.token"
      sleep 5
    done
    sort -u "$dir/surnames.txt.part" >"$dir/surnames.txt" && rm -f "$dir/surnames.txt.part" "$dir/surnames.txt.token"
  fi
  names_verify "$data" "$(dirname "${BASH_SOURCE[0]}")/names-sources.tsv" || true
}
