#!/usr/bin/env bash
# shellcheck disable=SC2016 # text in single quotes is intended
# Tests for the return value of `./dev.sh test`: dev.sh runs with a fake `go` that answers per part of the run.
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/test/testlib.sh
. "$here/testlib.sh"
unset GDV_CORES GDV_NICE FAKE_FAST FAKE_SLOW FAKE_SINGLE
root="$(cd "$here/../.." && pwd -P)"
# shellcheck source=/dev/null
. "$root/scripts/tools.env"
tmp="$(cd "$(mktemp -d "${TMPDIR:-/tmp}/gdv-devtest.XXXXXX")" && pwd)"
T_CLEANUP='rm -rf "$tmp"'
mkdir -p "$tmp/tools/go-$GO_VERSION/bin" "$tmp/data"

# fake go: FAKE_FAST (tests without TestReal), FAKE_SLOW (only TestReal) and FAKE_SINGLE (the caller's own -run/-skip) are its return values
cat >"$tmp/tools/go-$GO_VERSION/bin/go" <<EOS
#!/usr/bin/env bash
case "\$1" in
  version) echo "go version go$GO_VERSION linux/amd64"; exit 0 ;;
  env) echo 0; exit 0 ;;
esac
case " \$* " in
  *" -skip ^TestReal "*) exit "\${FAKE_FAST:-0}" ;;
  *" -run ^TestReal "*) exit "\${FAKE_SLOW:-0}" ;;
esac
exit "\${FAKE_SINGLE:-0}"
EOS
chmod +x "$tmp/tools/go-$GO_VERSION/bin/go"

# dev_test <fast> <slow> <single> <dev.sh arguments>: the return value of ./dev.sh test
dev_test() {
  local rc=0 fast="$1" slow="$2" single="$3"
  shift 3
  FAKE_FAST="$fast" FAKE_SLOW="$slow" FAKE_SINGLE="$single" GDV_TOOLS="$tmp/tools" GDV_DATA="$tmp/data" GDV_OFFLINE=1 GDV_NO_LOCK=1 \
    "$root/dev.sh" test "$@" >/dev/null 2>&1 || rc=$?
  echo "$rc"
}

equal split-both-pass 0 "$(dev_test 0 0 0 ./...)"
equal split-fast-fails 1 "$(dev_test 1 0 0 ./...)"
equal split-real-data-fails 1 "$(dev_test 0 1 0 ./...)"
equal split-both-fail 1 "$(dev_test 1 1 0 ./...)"
equal split-default-packages-fail 1 "$(dev_test 0 1 0)"
equal single-run-passes 0 "$(dev_test 1 1 0 -run TestX ./...)"
equal single-run-fails 1 "$(dev_test 0 0 1 -run TestX ./...)"
equal single-skip-fails 1 "$(dev_test 0 0 1 -skip TestX ./...)"

# mutation: the first argument is the package, unless it is a flag; everything else goes to gremlins
cat >"$tmp/tools/bin-gremlins" <<'EOS'
#!/usr/bin/env bash
echo "$*" >"$FAKE_GREMLINS_LOG"
EOS
mkdir -p "$tmp/tools/bin"
mv "$tmp/tools/bin-gremlins" "$tmp/tools/bin/gremlins"
chmod +x "$tmp/tools/bin/gremlins"
mutation_args() {
  FAKE_GREMLINS_LOG="$tmp/gremlins.log" GDV_TOOLS="$tmp/tools" GDV_DATA="$tmp/data" GDV_OFFLINE=1 GDV_NO_LOCK=1 \
    "$root/dev.sh" mutation "$@" >/dev/null 2>&1 || true
  cat "$tmp/gremlins.log"
}
equal mutation-default "unleash ./..." "$(mutation_args)"
equal mutation-package "unleash ./catalog" "$(mutation_args ./catalog)"
equal mutation-package-flags "unleash . --workers 3" "$(mutation_args . --workers 3)"
equal mutation-only-flags "unleash ./... --test-selection --workers 3" "$(mutation_args --test-selection --workers 3)"
