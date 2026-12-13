#!/usr/bin/env bash
# The release helpers of dev.sh (sourced; tests: scripts/test/release_test.sh). They derive the next version from the
# Conventional Commits since the last tag and draft the CHANGELOG section; nothing here pushes, and nothing tags
# unless the caller says so. Needs lib.sh (semver_ok, semver_newer, semver_highest, changelog_section).
# Run under bash 3.2 (macOS) and bash 5 (Linux).

# commits_parse: reads `git log --no-merges --format='%s%n%b%x1e'` on stdin and prints one line per commit:
#   <type> TAB <breaking 0|1> TAB <scope> TAB <description>
# A subject that is no Conventional Commit has the type "other". Breaking: "!" before the colon, or a body line that
# starts with "BREAKING CHANGE:" or "BREAKING-CHANGE:".
commits_parse() {
  awk 'BEGIN { RS = "\036"; FS = "\n" }
    NF == 0 || ($0 ~ /^[ \n]*$/) { next }
    {
      sub(/^\n+/, "")
      subject = $1; type = "other"; scope = ""; breaking = 0; desc = subject
      if (match(subject, /^[a-z]+(\([^)]*\))?!?: /)) {
        head = substr(subject, 1, RLENGTH - 2); desc = substr(subject, RLENGTH + 1)
        if (head ~ /!$/) { breaking = 1; sub(/!$/, "", head) }
        if (head ~ /\(/) { scope = head; sub(/^[^(]*\(/, "", scope); sub(/\)$/, "", scope); sub(/\(.*$/, "", head) }
        type = head
      }
      for (i = 2; i <= NF; i++) if ($i ~ /^BREAKING[ -]CHANGE:/) breaking = 1
      printf "%s\t%d\t%s\t%s\n", type, breaking, scope, desc
    }'
}

# release_level: reads the lines of commits_parse and prints the highest bump they ask for: major, minor, patch or none
# (breaking: major; feat: minor; fix and perf: patch; docs, test, chore, build, ci, style, refactor and others: none).
release_level() {
  local type breaking level=none
  while IFS="$(printf '\t')" read -r type breaking _ _; do
    if [ "$breaking" = 1 ]; then level="major"
    elif [ "$type" = feat ] && [ "$level" != major ]; then level="minor"
    elif { [ "$type" = fix ] || [ "$type" = perf ]; } && [ "$level" = none ]; then level="patch"
    fi
  done
  printf '%s' "$level"
}

# next_version <latest tag or ""> <level>: the version the commits call for. Without a tag the first release is v0.1.0.
# While the major version is 0 a breaking change raises the minor version (CLAUDE.md: v0.x may break the API).
# Prints nothing and fails for the level "none".
next_version() {
  local latest="$1" level="$2" v major minor patch
  if [ -z "$latest" ]; then printf 'v0.1.0'; return 0; fi
  v="${latest#v}"
  major="${v%%.*}"; v="${v#*.}"; minor="${v%%.*}"; patch="${v#*.}"
  if [ "$level" = major ] && [ "$major" = 0 ]; then level="minor"; fi
  case "$level" in
    major) printf 'v%d.0.0' $((major + 1)) ;;
    minor) printf 'v%d.%d.0' "$major" $((minor + 1)) ;;
    patch) printf 'v%d.%d.%d' "$major" "$minor" $((patch + 1)) ;;
    *) return 1 ;;
  esac
}

# version_matches <asked> <derived>: refuses a version that is not the one the commits call for.
version_matches() { [ "$1" = "$2" ]; }

# changelog_draft <version> <date> <latest>: reads the lines of commits_parse and prints the section "## [X.Y.Z] - date"
# in the form of CHANGELOG.md: breaking changes first (named v0.x while the major version is 0), then Added (feat),
# Fixed (fix) and Changed (perf and refactor). Commits of other types (docs, test, chore, build, ci, style) are left out.
# The draft is a start for the text that a person edits; it lists commits, not what a user notices.
changelog_draft() {
  local version="$1" date="$2" breaking_title="Changed — Breaking" lines
  lines="$(cat)"
  case "$version" in v0.*) breaking_title="Changed — Breaking (v0.x)" ;; esac
  printf '## [%s] - %s\n' "${version#v}" "$date"
  draft_group "$breaking_title" "$lines" 'breaking'
  draft_group "Added" "$lines" 'feat'
  draft_group "Fixed" "$lines" 'fix'
  draft_group "Changed" "$lines" 'change'
}

# draft_group <title> <lines> <which>: one "### title" block, or nothing if the group is empty.
draft_group() {
  local title="$1" lines="$2" which="$3" out
  out="$(printf '%s\n' "$lines" | awk -F'\t' -v which="$which" '
    {
      type = $1; breaking = $2; scope = $3; desc = $4
      keep = 0
      if (which == "breaking") keep = (breaking == 1)
      else if (breaking == 1) keep = 0
      else if (which == "feat") keep = (type == "feat")
      else if (which == "fix") keep = (type == "fix")
      else if (which == "change") keep = (type == "perf" || type == "refactor")
      if (!keep) next
      printf "- %s%s\n", (scope != "" ? scope ": " : ""), desc
    }')"
  [ -n "$out" ] || return 0
  printf '\n### %s\n\n%s\n' "$title" "$out"
}

# release_requirements <version> <changelog> <latest> <branch> <clean 0|1>: checks what a tag needs (without `check`);
# prints one line per violation and fails if there is one. The version must be valid, newer than the latest tag, and
# the CHANGELOG must have a non-empty section for it; the work tree is clean and on main. Nothing here looks at a remote:
# a release is tagged locally, and pushing is a decision of its own.
release_requirements() {
  local version="$1" changelog="$2" latest="$3" branch="$4" clean="$5" rc=0
  if ! semver_ok "$version"; then
    echo "Version \"${version}\" is not vX.Y.Z (semantic versioning, no leading zeros)."; rc=1
  elif ! semver_newer "$version" "$latest"; then
    echo "Version $version is not newer than the latest tag $latest."; rc=1
  fi
  [ "$branch" = main ] || { echo "Releases are made on main only (current: ${branch:-detached HEAD})."; rc=1; }
  [ "$clean" = 1 ] || { echo "There are uncommitted changes."; rc=1; }
  if semver_ok "$version" && ! changelog_section "$version" "$changelog" >/dev/null; then
    echo "CHANGELOG.md has no (non-empty) section \"## [${version#v}]\"."; rc=1
  fi
  return "$rc"
}

# changelog_insert <file> <draft file>: puts the draft section of a version into the changelog directly above the newest
# released section, below "## [Unreleased]" if there is one (notes that wait under Unreleased are moved by hand). Fails (and changes nothing) if the changelog already has a
# section of that version, or has no place to put it.
changelog_insert() {
  local file="$1" draft="$2" version tmp
  version="$(sed -n '1s/^## \[\([^]]*\)\].*/\1/p' "$draft")"
  [ -n "$version" ] || { echo "The draft has no \"## [X.Y.Z]\" line." >&2; return 1; }
  if grep -q "^## \[$version\]" "$file"; then echo "CHANGELOG.md already has a section [$version]." >&2; return 1; fi
  tmp="$(mktemp "${TMPDIR:-/tmp}/gdv-changelog.XXXXXX")"
  awk -v draft="$draft" '
    function emit(line) { print line; last = line }
    function put(   line) { if (last != "") emit(""); while ((getline line < draft) > 0) emit(line); emit(""); done = 1 }
    /^## \[/ && !/^## \[Unreleased\]/ && !done { put() }
    { emit($0) }
    END { if (!done) put() }
  ' "$file" >"$tmp" && mv "$tmp" "$file"
}

# release_range <latest>: the git revision range of the commits since the last tag (all of them without a tag).
release_range() { if [ -n "$1" ]; then printf '%s..HEAD' "$1"; else printf 'HEAD'; fi; }

# release_plan <root> <latest>: prints "<version> <level> <count>" for the commits since the last tag; fails if they ask for no
# release (nothing but docs, tests and chores, or no commit at all) while a tag exists.
release_plan() {
  local root="$1" latest="$2" parsed level version count
  parsed="$(git -C "$root" log --no-merges --format='%s%n%b%x1e' "$(release_range "$latest")" | commits_parse)"
  count="$(printf '%s' "$parsed" | grep -c . || true)"
  level="$(printf '%s\n' "$parsed" | release_level)"
  if [ -z "$latest" ]; then
    printf 'v0.1.0 first %s' "$count"
    return 0
  fi
  version="$(next_version "$latest" "$level")" || { printf 'none none %s' "$count"; return 1; }
  printf '%s %s %s' "$version" "$level" "$count"
}

# command_release [vX.Y.Z] [--draft] [--tag] [--dry-run]: ./dev.sh release (its text is in `./dev.sh help`). Needs ROOT (the
# repository), command_check and the functions above; the caller is in the repository.
command_release() {
  local asked="" tag=0 draft=0 dry=0 a latest branch clean=1 plan derived level count message date out
  for a in "$@"; do
    case "$a" in
      --tag) tag=1 ;; --draft) draft=1 ;; --dry-run) dry=1 ;;
      -*) echo "Unknown option: $a" >&2; return 2 ;;
      *) asked="$a" ;;
    esac
  done
  latest="$(git tag --list 'v*' | semver_highest)"
  branch="$(git rev-parse --abbrev-ref HEAD 2>/dev/null || true)"
  [ -z "$(git status --porcelain)" ] || clean=0
  # shellcheck disable=SC2153 # ROOT is the repository, set by dev.sh
  plan="$(release_plan "$ROOT" "$latest")" || { echo "No release is due: the commits since ${latest:-the start} are no feat, fix or breaking change." >&2; return 1; }
  read -r derived level count <<<"$plan"
  # the first release may be v1.0.0 instead of v0.1.0: a project that is public from its first commit starts there
  if [ "$level" = first ] && [ "$asked" = v1.0.0 ]; then derived="$asked"; fi
  if [ "$level" = first ]; then
    echo "Latest tag: none. $count commits; the first release is $derived."
  else
    echo "Latest tag: $latest. $count commits since, they call for a $level change: $derived."
  fi
  if [ -n "$asked" ] && ! version_matches "$asked" "$derived"; then
    echo "$asked does not match what the Conventional Commits call for ($derived)." >&2
    echo "Release aborted." >&2
    return 1
  fi
  date="$(date +%Y-%m-%d)"
  out="$(git log --no-merges --format='%s%n%b%x1e' "$(release_range "$latest")" | commits_parse | changelog_draft "$derived" "$date")"
  if [ "$draft" = 1 ]; then
    local tmp
    tmp="$(mktemp "${TMPDIR:-/tmp}/gdv-draft.XXXXXX")"
    printf '%s\n' "$out" >"$tmp"
    if grep -q "^## \[${derived#v}\]" "$ROOT/CHANGELOG.md"; then
      echo "CHANGELOG.md already has a section [${derived#v}]." >&2; rm -f "$tmp"; return 1
    fi
    if [ "$dry" = 1 ]; then echo "[dry-run] Would add to CHANGELOG.md:"; sed 's/^/[dry-run]   /' "$tmp"; rm -f "$tmp"; return 0; fi
    changelog_insert "$ROOT/CHANGELOG.md" "$tmp" || { rm -f "$tmp"; return 1; }
    rm -f "$tmp"
    echo "Draft added to CHANGELOG.md: edit it by hand, commit it on main, then run ./dev.sh release $derived --tag."
    return 0
  fi
  if [ "$tag" = 0 ]; then
    printf '%s\n' "$out"
    echo "Nothing was changed. --draft writes this section into CHANGELOG.md; --tag creates the tag $derived locally."
    return 0
  fi
  if git rev-parse -q --verify "refs/tags/$derived" >/dev/null 2>&1; then
    echo "The tag $derived already exists." >&2; return 1
  fi
  if ! message="$(release_requirements "$derived" "$ROOT/CHANGELOG.md" "$latest" "$branch" "$clean")"; then
    echo "$message" >&2
    echo "Release aborted." >&2
    return 1
  fi
  echo "Requirements met (branch $branch, state $(git rev-parse --short=12 HEAD))."
  if [ "$dry" = 1 ]; then
    echo "[dry-run] Would run:"
    echo "[dry-run]   ./dev.sh check"
    echo "[dry-run]   git tag -a $derived -m \"Release $derived\""
    echo "[dry-run] Changelog section:"
    changelog_section "$derived" "$ROOT/CHANGELOG.md" | sed 's/^/[dry-run]   /'
    return 0
  fi
  begin_heavy || return 1 # only one full run at a time
  command_check || { echo "check is red - release aborted." >&2; return 1; }
  git tag -a "$derived" -m "Release $derived"
  echo "Release $derived tagged locally. Nothing was pushed: push the tag yourself (git push origin $derived) when you publish."
}
