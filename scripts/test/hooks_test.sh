#!/usr/bin/env bash
# shellcheck disable=SC2016,SC2094 # text in single quotes is intended; the stage helper writes a file the reader never opens
# Tests for .githooks/commit-msg and .githooks/pre-commit (real commits in a throwaway repo, golangci-lint as a stand-in).
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
repo_root="$(cd "$here/../.." && pwd -P)"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/gdv-hooktest.XXXXXX")"
T_CLEANUP='rm -rf "$tmp"'

# --- commit-msg directly
msg="$tmp/msg"
message_ok() { printf '%s\n' "$1" >"$msg"; "$repo_root/.githooks/commit-msg" "$msg"; }
for m in 'feat: add reader' 'fix(parser): handle empty line' 'docs: describe catalog' 'chore(ci)!: drop old runner' \
  'test(record): cover edge case' 'refactor: split file' 'perf: faster scan' 'style: format' 'build: pin go' 'ci: add workflow' \
  'Merge branch main' 'fixup! feat: x'; do
  succeeds "msg-ok $m" message_ok "$m"
done
long="feat: $(printf 'a%.0s' $(seq 1 70))"
for m in 'Add reader' 'feat: Add reader' 'feat: add reader.' 'feature: add reader' 'feat add reader' 'feat(): add' 'feat:add' 'feat: ' '' "$long" 'Feat: add'; do
  fails "msg-bad $m" message_ok "$m"
done
printf 'Add reader\n' >"$msg"
bad_out="$("$repo_root/.githooks/commit-msg" "$msg" 2>&1 || true)"
contains msg-example "$bad_out" "Example: fix(catalog): reject overlapping fields"
succeeds msg-72 message_ok "feat: $(printf 'a%.0s' $(seq 1 66))"
printf '# comment\nfeat: add x\n\nRefs #1\n' >"$msg"; succeeds msg-comment "$repo_root/.githooks/commit-msg" "$msg"
printf 'oops\n\nRefs #1\n' >"$msg"; fails msg-body-ok-but-subject "$repo_root/.githooks/commit-msg" "$msg"

# --- pre-commit in a throwaway repo
r="$tmp/repo"
mkdir -p "$r" "$tmp/wz/bin"
# Stand-in: reports a diff if a given file contains BAD
cat >"$tmp/wz/bin/golangci-lint" <<'EOS'
#!/usr/bin/env bash
[ "$1" = fmt ] && [ "$2" = --diff ] || { echo "unexpected call: $*" >&2; exit 2; }
shift 2
for f in "$@"; do
  if grep -q BAD "$f"; then echo "--- $f"; echo "+++ $f"; echo "-BAD"; fi
done
exit 0
EOS
chmod +x "$tmp/wz/bin/golangci-lint"
(
  cd "$r"
  git init -q -b main
  git config user.email t@example.org; git config user.name T
  git config core.hooksPath "$repo_root/.githooks"
  echo x >README
  cp "$repo_root/.gitattributes" .gitattributes
  git add README .gitattributes
  GDV_TOOLS="$tmp/wz" git commit -q -m 'chore: init'
) || fail "throwaway repo could not be created"

attempt() { # attempt <name> <expected ok|red> - the index is already staged; the hook runs via a real commit
  local name="$1" expected="$2" rc=0 out
  out="$(cd "$r" && GDV_TOOLS="$tmp/wz" git commit -q -m 'chore: probe' 2>&1)" || rc=$?
  if [ "$expected" = ok ] && [ "$rc" = 0 ]; then ok
  elif [ "$expected" = red ] && [ "$rc" != 0 ]; then ok
  else fail "$name: expected $expected, return value $rc: $out"; fi
  LAST_OUTPUT="$out"
  (cd "$r" && git reset -q --hard HEAD && git clean -fdq)
}
stage() { (cd "$r" && mkdir -p "$(dirname "$1")" && cat >"$1" && git add -f "$1"); }

printf 'package a\n' | stage a.go;                       attempt go-clean ok
printf 'package a\n// BAD\n' | stage a.go;               attempt go-unformatted red
contains go-message "$LAST_OUTPUT" "not formatted"
printf 'package a\n// BAD\n' | stage a_test.go;          attempt go-test-unformatted red
printf 'BAD\n' | stage doc.md;                           attempt non-go-ignored ok
printf '0100  Record\n' | stage testdata/small.gdv;        attempt gdv-in-testdata ok
printf '0100  Record\n' | stage pkg/testdata/sub/x.gdv;    attempt gdv-in-deep-testdata ok
printf '0100  Record\n' | stage data.gdv;                 attempt gdv-outside red
contains gdv-message "$LAST_OUTPUT" "testdata/"
printf '0100  Record\n' | stage sample/x.GDV;              attempt gdv-upper-outside red
printf '0100  Record\n' | stage mytestdata/x.gdv;          attempt gdv-wrong-folder red
head -c 1048577 /dev/zero | tr '\0' a | stage testdata/big.gdv; attempt gdv-over-1mb red
head -c 1048577 /dev/zero | tr '\0' a | stage assets/big.bin;   attempt file-over-1mb red
head -c 1048576 /dev/zero | tr '\0' a | stage assets/exact.bin;   attempt file-exactly-1mb ok
# The official description is recognised by what only its files have, not by the root element: invented fixtures with
# root service (and an inline DTD) must pass. Markers are built here so that this file holds none of them whole.
printf '<?xml version="1.0"?>\n<!DOCTYPE service [<!-- x -->]>\n<service><satzarten/></service>\n' | stage testdata/x.xml; attempt invented-service-xml ok
printf '<service><techinfo></techinfo></service>\n' | stage docs/x.txt; attempt invented-service-root ok
vu_name="VU-Verm""ittler"; vu_tech="VUVerm""ittler"; vip="VIP-PAGE GE""NERATOR"
printf '<service><info><name>%s</name></info></service>\n' "$vu_name" | stage docs/x.xml; attempt name-without-technical-name ok
printf '<service><feld referenz="%s-1"/></service>\n' BN | stage docs/x.xml; attempt official-identifier red
contains identifier-message "$LAST_OUTPUT" "official GDV description"
printf '<service><feld referenz="BX-1"/></service>\n' | stage docs/x.xml; attempt other-identifier ok
printf '<info><name>%s</name><technischerName>%s</technischerName></info>\n' "$vu_name" "$vu_tech" | stage docs/x.xml; attempt official-info-block red
# the description as Go code (catalog/data_*.go, internal/gdvgen): German field names and texts are no official file; the markers
# of the official files stay red there too, as does anything hidden in it
printf 'package catalog\n\nfunc layouts0200() []LayoutData {\n\treturn []LayoutData{{RecordType: "0200", Fields: []Field{{Name: "Versicherungsschein-Nummer", Pos: 14, Len: 17}}}}\n}\n' | stage catalog/data_0200.go; attempt description-as-go-code ok
printf 'package catalog\n\n// <feld referenz="%s-1"/>\n' BN | stage catalog/data_0200.go; attempt official-identifier-in-go-code red
printf 'package catalog\n\nvar x = "%s"\n' "$(printf 'PK\003\004')" | stage catalog/data_0200.go; attempt archive-in-go-code red
head -c 1048577 /dev/zero | tr '\0' a | stage catalog/data_0220.go; attempt go-code-over-1mb red
# the real files, taken from the cache at test time (never copied into the repository); with GDV_REQUIRE=1 a missing
# cache is a failure
cache="${GDV_DATA:-$HOME/.cache/gdv}/source"
have() { # have <file> - true if the cache file is there; else a failure with GDV_REQUIRE=1, a visible skip otherwise
  [ -f "$1" ] && return 0
  if [ "${GDV_REQUIRE:-0}" = 1 ]; then fail "the official file $1 is missing (./dev.sh catalog)"; else echo "SKIP: $1 is missing (./dev.sh catalog)"; fi
  return 1
}
for page in rel2023/ds0001.htm rel2023/anl5.htm; do
  if have "$cache/$page"; then
    stage "docs/$(basename "$page")" <"$cache/$page"; attempt "official-page-$(basename "$page")" red
  fi
done
for sample in musterdatei_041222.txt musterdatei_kfzantrag.txt; do
  if have "$cache/$sample"; then
    stage "docs/$sample" <"$cache/$sample"; attempt "known-checksum-$sample" red
    contains "checksum-message-$sample" "$LAST_OUTPUT" "official GDV description"
    { cat "$cache/$sample"; echo changed; } | stage "docs/$sample"; attempt "changed-$sample" ok
  fi
done
# the third-party files of the manifest (links and hashes only, nothing committed) are blocked like the official ones; below
# testdata/third_party/<source>/ only a hash that the SOURCE of the same folder names (line "SHA-256:") passes, and only with a LICENSE
# beside it; the worst files of the class (a copy of the GDV sample, a file with a person's name in its name) stay red there too
third="${GDV_DATA:-$HOME/.cache/gdv}/extern"
stage_source() { # stage_source <dir> <sha256>: a SOURCE that names the hash
  printf 'garbage.gdv\n  SHA-256:   %s (40 bytes)\n' "$2" | stage "$1/SOURCE"
}
if have "$third/opengdv/garbage.gdv"; then
  g="$third/opengdv/garbage.gdv"; gsha="$(shasum -a 256 "$g" | cut -d' ' -f1)"
  d=testdata/third_party/opengdv
  stage docs/garbage.txt <"$g"; attempt third-party-checksum-outside red
  contains third-party-message "$LAST_OUTPUT" "is a third-party file"
  stage "$d/garbage.gdv" <"$g"; printf 'Copyright (c) x\n' | stage "$d/LICENSE"; stage_source "$d" "$gsha"; attempt third-party-reviewed-folder ok
  (cd "$r" && git reset -q --hard HEAD~1) # the commit that passed is taken back
  stage "$d/garbage.gdv" <"$g"; stage_source "$d" "$gsha"; attempt third-party-without-license red
  contains third-party-without-license-message "$LAST_OUTPUT" "LICENSE"
  stage "$d/garbage.gdv" <"$g"; printf 'Copyright (c) x\n' | stage "$d/LICENSE"; attempt third-party-without-source red
  stage "$d/garbage.gdv" <"$g"; printf 'Copyright (c) x\n' | stage "$d/LICENSE"; stage_source "$d" "$(printf x | shasum -a 256 | cut -d' ' -f1)"; attempt third-party-source-names-another-hash red
  contains third-party-other-hash-message "$LAST_OUTPUT" "SOURCE"
  # the license and the source may already be in the repository: only the file is new
  (cd "$r" && mkdir -p "$d" && printf 'Copyright (c) x\n' >"$d/LICENSE" && printf 'SHA-256:   %s\n' "$gsha" >"$d/SOURCE" && git add -f "$d" && GDV_TOOLS="$tmp/wz" git commit -q -m 'chore: license and source')
  stage "$d/garbage.gdv" <"$g"; attempt third-party-license-and-source-in-tree ok
  (cd "$r" && git reset -q --hard HEAD~2)
  stage testdata/other/garbage.gdv <"$g"; attempt third-party-checksum-other-testdata red
  { cat "$g"; echo changed; } | stage docs/garbage.txt; attempt third-party-changed ok
fi
worst_in_folder() { # worst_in_folder <name> <cache file>: below the folder of a reviewed file (LICENSE, SOURCE naming only garbage.gdv) it is red
  local f="$2" dd=testdata/third_party/worst
  have "$f" || return 0
  stage "$dd/$(basename "$f")" <"$f"; printf 'Copyright (c) x\n' | stage "$dd/LICENSE"; stage_source "$dd" "$(shasum -a 256 "$third/opengdv/garbage.gdv" | cut -d' ' -f1)"
  attempt "$1" red
  contains "$1-message" "$LAST_OUTPUT" "SOURCE"
}
# the GDV sample file with LF instead of CRLF (the hash is of a third-party row, the content is the GDV's), a file whose name is
# a person's, a copy of a sample file, and the file with UTF-8 re-encoding
worst_in_folder third-party-gdv-sample-lf "$third/gdv.xport/musterdatei_041222.txt"
worst_in_folder third-party-multi-package "$third/opengdv/multi_package.gdv"
worst_in_folder third-party-gdv-example "$third/github-csanders194/gdv_example.txt"
if have "$third/insurers/deurag/GDV_DEURAG_Feldbeschreibung.pdf"; then
  stage testdata/third_party/deurag.pdf <"$third/insurers/deurag/GDV_DEURAG_Feldbeschreibung.pdf"; attempt insurer-document-never red
  contains insurer-document-message "$LAST_OUTPUT" "document of an insurer"
  case "$LAST_OUTPUT" in *"official GDV description"*) fail "insurer-document-message names the GDV: $LAST_OUTPUT" ;; *) ok ;; esac
fi
# blob and working tree differ for CRLF files: the checksum is of the file as it lies in the working tree
printf 'a\r\nb\r\n' | stage docs/crlf.txt; attempt crlf-text ok
# archives and text in other encodings, built here
printf 'PK\003\004rest' | stage docs/x.dat; attempt zip-magic red
printf 'text PK\003\004 in the middle' | stage docs/x.dat; attempt zip-magic-anywhere red
printf '\037\213\010rest' | stage docs/x.dat; attempt gzip-magic red
printf '\377\376a\000b\000' | stage docs/x.txt; attempt utf16le-bom red
printf '\376\377\000a\000b' | stage docs/x.txt; attempt utf16be-bom red
printf 'a\000b\000c\000d\000e\000f\000g\000h\000' | stage docs/x.txt; attempt utf16-without-bom-interleaved red
# the quantity rule: at most 50 element starts of the kinds the official XML has, any case, any quotes
many() { local n="$1" i; for ((i = 0; i < n; i++)); do printf '<feldreferenz a="1"/>\n'; done; }
many 50 | stage docs/q.xml; attempt fifty-elements ok
many 51 | stage docs/q.xml; attempt fifty-one-elements red
contains quantity-message "$LAST_OUTPUT" "official GDV description"
for tag in feld eintrag Feld satzart Satzart; do
  for ((i = 0; i < 51; i++)); do printf '<%s x="1">\n' "$tag"; done | stage docs/q.xml; attempt "many-$tag" red
done
printf '<service><feld referenz = '"'"'%s-1'"'"'/></service>\n' BN | stage docs/x.xml; attempt identifier-single-quotes red
printf '<service><feld referenz  =  "%s-1"/></service>\n' BN | stage docs/x.xml; attempt identifier-spaces red
printf '<!-- %s -->\n' "$vip" | stage docs/x.html; attempt page-generator-marker red
printf 'The structure begins with <!DOCTYPE service and <service> in the text\n' | stage docs/mention.md; attempt mention-in-text ok
printf '<root><a/></root>\n' | stage testdata/ok.xml;    attempt other-xml ok
# git conflict markers at the line start (built here, so this file holds no marker line itself)
open_mark="$(printf '<%.0s' 1 2 3 4 5 6 7)"; close_mark="$(printf '>%.0s' 1 2 3 4 5 6 7)"
printf 'a\n%s HEAD\nb\n' "$open_mark" | stage notes.md;        attempt conflict-open red
contains conflict-message "$LAST_OUTPUT" "conflict marker"
printf 'a\n%s main\n' "$close_mark" | stage notes.md;           attempt conflict-close red
printf '%s\n' "$open_mark" | stage notes.md;                    attempt conflict-open-bare red
printf 'a\n%s HEAD\n' "$open_mark" | stage .githooks/x;         attempt conflict-in-script red
printf '%s\r\n' "$open_mark" | stage notes.md;                attempt conflict-bare-cr red
printf 'a\n%s\tHEAD\n' "$close_mark" | stage notes.md;         attempt conflict-tab red
printf '%stext\n' "$close_mark" | stage notes.md;               attempt seven-quotes-no-space ok
printf 'text %s HEAD\n  %s x\n%s7\n' "$open_mark" "$close_mark" "$open_mark" | stage notes.md; attempt marker-not-at-line-start ok
# without the tool: Go files are rejected instead of passing silently
printf 'package a\n' | stage a.go
rc=0; (cd "$r" && GDV_TOOLS="$tmp/empty" PATH="/usr/bin:/bin" git commit -q -m 'chore: probe') >/dev/null 2>&1 || rc=$?
if [ "$rc" != 0 ]; then ok; else fail "without golangci-lint the commit should fail"; fi
