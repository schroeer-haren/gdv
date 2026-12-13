#!/usr/bin/env bash
# shellcheck disable=SC2015,SC2018,SC2019 # A && B || C is intended; tr with A-Z under LC_ALL=C
# Installs the tools from scripts/tools.env into $GDV_TOOLS (default ~/.local/gdv-tools), without sudo and safe to run any number of
# times. Sourced by dev.sh. macOS arm64/amd64 and Linux amd64 (arm64 experimental).

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

# Determines os and arch in Go's naming scheme (darwin|linux, arm64|amd64)
detect_platform() {
  PF_OS="$(uname -s | tr 'A-Z' 'a-z')"
  case "$(uname -m)" in
    arm64 | aarch64) PF_ARCH=arm64 ;;
    x86_64 | amd64) PF_ARCH=amd64 ;;
    *) echo "Unknown architecture: $(uname -m)" >&2; return 1 ;;
  esac
  case "$PF_OS" in darwin | linux) ;; *) echo "Unsupported system: $PF_OS" >&2; return 1 ;; esac
}

# download_checked <url> <target> <sha256>: downloads into a temporary file and moves it only after the checksum matches
download_checked() {
  local url="$1" target="$2" want="$3" got
  curl -fsSL --retry 3 --connect-timeout 20 -o "$target.part" "$url" || { rm -f "$target.part"; echo "Download failed: $url" >&2; return 1; }
  got="$(sha256_of "$target.part")"
  if [ "$got" != "$want" ]; then
    rm -f "$target.part"
    echo "Checksum mismatch: $url (expected $want, got $got)" >&2
    return 1
  fi
  mv -f "$target.part" "$target"
}

install_go() {
  local wz="$1" target tmp sha
  target="$wz/go-$GO_VERSION"
  if [ -x "$target/bin/go" ] && [ "$("$target/bin/go" version | awk '{print $3}')" = "go$GO_VERSION" ]; then
    echo "Go $GO_VERSION is installed."; return 0
  fi
  command -v jq >/dev/null 2>&1 || { echo "jq is missing (needed for the Go checksum)." >&2; return 1; }
  tmp="$(mktemp -d "${TMPDIR:-/tmp}/gdv-go.XXXXXX")"
  # checksum from the download list of go.dev, not from the file itself
  sha="$(curl -fsSL --retry 3 'https://go.dev/dl/?mode=json&include=all' | jq -r --arg v "go$GO_VERSION" --arg os "$PF_OS" --arg arch "$PF_ARCH" \
    '.[] | select(.version==$v) | .files[] | select(.os==$os and .arch==$arch and .kind=="archive") | .sha256')"
  [ -n "$sha" ] || { echo "No checksum found for Go $GO_VERSION ($PF_OS/$PF_ARCH)." >&2; rm -rf "$tmp"; return 1; }
  download_checked "https://go.dev/dl/go$GO_VERSION.$PF_OS-$PF_ARCH.tar.gz" "$tmp/go.tar.gz" "$sha" || { rm -rf "$tmp"; return 1; }
  mkdir "$tmp/x" && tar -xzf "$tmp/go.tar.gz" -C "$tmp/x" || { rm -rf "$tmp"; return 1; }
  rm -rf "$target.new"
  mv "$tmp/x/go" "$target.new" && rm -rf "$target" && mv "$target.new" "$target" || { rm -rf "$tmp"; return 1; }
  rm -rf "$tmp"
  echo "Go $GO_VERSION installed."
}

install_golangci() {
  local wz="$1" tmp url name sha
  if [ "$("$wz/bin/golangci-lint" version --short 2>/dev/null | sed 's/^v//')" = "$GOLANGCI_LINT_VERSION" ]; then
    echo "golangci-lint $GOLANGCI_LINT_VERSION is installed."; return 0
  fi
  tmp="$(mktemp -d "${TMPDIR:-/tmp}/gdv-gl.XXXXXX")"
  url="https://github.com/golangci/golangci-lint/releases/download/v$GOLANGCI_LINT_VERSION"
  name="golangci-lint-$GOLANGCI_LINT_VERSION-$PF_OS-$PF_ARCH"
  sha="$(curl -fsSL --retry 3 "$url/golangci-lint-$GOLANGCI_LINT_VERSION-checksums.txt" | awk -v d="$name.tar.gz" '$2==d {print $1}')"
  [ -n "$sha" ] || { echo "No checksum found for $name." >&2; rm -rf "$tmp"; return 1; }
  download_checked "$url/$name.tar.gz" "$tmp/gl.tar.gz" "$sha" || { rm -rf "$tmp"; return 1; }
  mkdir "$tmp/x" && tar -xzf "$tmp/gl.tar.gz" -C "$tmp/x" --strip-components=1 || { rm -rf "$tmp"; return 1; }
  cp "$tmp/x/golangci-lint" "$wz/bin/golangci-lint.new" && mv -f "$wz/bin/golangci-lint.new" "$wz/bin/golangci-lint" || { rm -rf "$tmp"; return 1; }
  rm -rf "$tmp"
  echo "golangci-lint $GOLANGCI_LINT_VERSION installed."
}

install_shellcheck() {
  local wz="$1" tmp var sha p
  if [ "$("$wz/bin/shellcheck" --version 2>/dev/null | sed -n 's/^version: //p')" = "$SHELLCHECK_VERSION" ]; then
    echo "shellcheck $SHELLCHECK_VERSION is installed."; return 0
  fi
  var="SHELLCHECK_SHA256_${PF_OS}_${PF_ARCH}"
  sha="${!var:-}"
  if [ -z "$sha" ]; then echo "shellcheck: no checksum is recorded for $PF_OS/$PF_ARCH - skipped." >&2; return 0; fi
  case "$PF_ARCH" in arm64) p=aarch64 ;; *) p=x86_64 ;; esac
  tmp="$(mktemp -d "${TMPDIR:-/tmp}/gdv-sc.XXXXXX")"
  download_checked "https://github.com/koalaman/shellcheck/releases/download/v$SHELLCHECK_VERSION/shellcheck-v$SHELLCHECK_VERSION.$PF_OS.$p.tar.xz" \
    "$tmp/sc.tar.xz" "$sha" || { rm -rf "$tmp"; return 1; }
  mkdir "$tmp/x" && tar -xJf "$tmp/sc.tar.xz" -C "$tmp/x" --strip-components=1 || { rm -rf "$tmp"; return 1; }
  cp "$tmp/x/shellcheck" "$wz/bin/shellcheck.new" && mv -f "$wz/bin/shellcheck.new" "$wz/bin/shellcheck" || { rm -rf "$tmp"; return 1; }
  rm -rf "$tmp"
  echo "shellcheck $SHELLCHECK_VERSION installed."
}

# go_install_stamped <wz> <name> <package> <version>: via `go install` with the pinned Go; rebuilt when the version or Go changes
go_install_stamped() {
  local wz="$1" name="$2" package="$3" version="$4" stamp
  stamp="$wz/stamps/$name-$version-go$GO_VERSION"
  if [ -f "$stamp" ] && [ -x "$wz/bin/$name" ]; then echo "$name $version is installed."; return 0; fi
  ( cd "${TMPDIR:-/tmp}" && PATH="$wz/go-$GO_VERSION/bin:$PATH" GOTOOLCHAIN=local GOFLAGS="" GOBIN="$wz/bin" \
      go install "$package@v$version" ) || { echo "$name $version could not be installed." >&2; return 1; }
  mkdir -p "$wz/stamps" && : >"$stamp"
  echo "$name $version installed."
}

install_tools() {
  local wz="$1" root="$2"
  command -v curl >/dev/null 2>&1 || { echo "curl is missing." >&2; return 1; }
  detect_platform || return 1
  mkdir -p "$wz/bin" "$wz/stamps"
  install_go "$wz" || return 1
  install_golangci "$wz" || return 1
  go_install_stamped "$wz" govulncheck golang.org/x/vuln/cmd/govulncheck "$GOVULNCHECK_VERSION" || return 1
  go_install_stamped "$wz" gremlins github.com/go-gremlins/gremlins/cmd/gremlins "$GREMLINS_VERSION" || return 1
  install_shellcheck "$wz" || return 1
  cp "$root/scripts/tools.env" "$wz/tools.env.installed"
  echo "Tools are in $wz."
}
