#!/usr/bin/env bash
# The tree is public: nothing in it may name the internal systems, hosts or data of its maintainers (sourced by dev.sh; tests:
# scripts/test/publiccheck_test.sh). The words are NOT in the tree, since a list of what is kept out would say what is kept out:
# the maintainers keep the list in a file of their own, one extended regular expression per line (`#` starts a comment), named by
# GDV_INTERNAL_WORDS (default ${GDV_DATA:-~/.cache/gdv}/internal-words.txt). Without the file the check is skipped, visibly.

# publiccheck_words: the path of the word list.
publiccheck_words() { printf '%s' "${GDV_INTERNAL_WORDS:-${GDV_DATA:-$HOME/.cache/gdv}/internal-words.txt}"; }

# publiccheck_check <root>: prints "<file>:<line>: <text>" for every match in a tracked or untracked (not ignored) file and fails if
# there is one. This script and its test are exempt.  A missing list is a visible skip, never a failure.
publiccheck_check() {
  local root="$1" words rc=0 out
  words="$(publiccheck_words)"
  if [ ! -f "$words" ]; then
    echo "publiccheck: no word list at $words (GDV_INTERNAL_WORDS): skipped"
    return 0
  fi
  local pattern
  pattern="$(grep -v -e '^#' -e '^$' "$words" | paste -sd'|' -)"
  out="$(cd "$root" && { git ls-files; git ls-files --others --exclude-standard; } 2>/dev/null | sort -u |
    grep -v -e '^scripts/publiccheck.sh$' -e '^scripts/test/publiccheck_test.sh$' |
    while IFS= read -r f; do [ -f "$f" ] && printf '%s\0' "$f"; done |
    xargs -0 grep -n -I -i -E -e "$pattern" 2>/dev/null || true)"
  if [ -n "$out" ]; then
    printf '%s\n' "$out" | cut -c1-200
    echo "publiccheck: internal words in the tree ($words)"
    rc=1
  fi
  return "$rc"
}
