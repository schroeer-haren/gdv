#!/usr/bin/env bash
# Every Go test named in the documents exists in the code (sourced by dev.sh; tests: scripts/test/doctests_test.sh).
# A document that cites a test which was renamed or never written sends the reader to nothing, and the claim it makes about
# covered behavior is not covered by anything.

# doctests_check <root>: looks at docs/*.md (also in folders below), CLAUDE.md, README.md and CONTRIBUTING.md under
# <root> and at every *_test.go below it (folders starting with a dot, and testdata, are not looked at; the root itself
# is, also as "."). Prints
# "<document>: <name> is no test of the code" for each missing name and returns 1.
doctests_check() {
  local root="$1" defined doc name rc=0 docs=()
  defined="$(find "$root" -mindepth 1 \( -name '.*' -o -name testdata \) -prune -o -name '*_test.go' -print0 |
    xargs -0 grep -hoE '^func (Test|Example)[A-Za-z0-9_]*' | sed 's/^func //' | LC_ALL=C sort -u)"
  while IFS= read -r doc; do docs+=("$doc"); done < <(find "$root" \( -path "$root/docs" -o -path "$root/docs/*" \) -name '*.md' -print
    for doc in CLAUDE.md README.md CONTRIBUTING.md; do [ -f "$root/$doc" ] && echo "$root/$doc"; done)
  for doc in "${docs[@]}"; do
    while IFS= read -r name; do
      grep -qxF -- "$name" <<<"$defined" || { echo "${doc#"$root"/}: $name is no test of the code"; rc=1; }
    done < <(grep -oE '\b(Test|Example)[A-Z0-9_][A-Za-z0-9_]*' "$doc" | LC_ALL=C sort -u)
  done
  return "$rc"
}
