#!/bin/sh
# Installs the prebuilt cdd binary on macOS or Linux.
#
#   sh -c "$(curl -fsSL https://raw.githubusercontent.com/jonasalessi/cdd-lint/main/install.sh)"
#   sh -c "$(wget -qO- https://raw.githubusercontent.com/jonasalessi/cdd-lint/main/install.sh)"
#   sh -c "$(fetch -o - https://raw.githubusercontent.com/jonasalessi/cdd-lint/main/install.sh)"
#
# Environment:
#   CDD_VERSION       release to install, such as v0.3.0 (default: the latest)
#   CDD_INSTALL_DIR   where to put cdd (default: $HOME/.local/bin)
#   CDD_DOWNLOAD_URL  where the release archives are (default: GitHub releases)
#
# curl, wget and fetch add no quarantine mark, so macOS runs the binary
# without the Gatekeeper warning that a browser download gets.
set -eu

REPO=jonasalessi/cdd-lint
INSTALL_DIR=${CDD_INSTALL_DIR:-$HOME/.local/bin}

fail() {
  echo "cdd install: $1" >&2
  exit 1
}

# download writes the content of url $1 to file $2 with the first fetcher found.
download() {
  if command -v curl >/dev/null; then
    curl -fsSL -o "$2" "$1"
  elif command -v wget >/dev/null; then
    wget -q -O "$2" "$1"
  elif command -v fetch >/dev/null; then
    fetch -q -o "$2" "$1"
  else
    fail "curl, wget or fetch is required"
  fi
}

detect_os() {
  case $(uname -s) in
    Darwin) echo darwin ;;
    Linux) echo linux ;;
    *) fail "$(uname -s) is not supported; on Windows, download the zip from https://github.com/$REPO/releases" ;;
  esac
}

detect_arch() {
  case $(uname -m) in
    x86_64 | amd64) echo amd64 ;;
    arm64 | aarch64) echo arm64 ;;
    *) fail "the $(uname -m) architecture is not supported" ;;
  esac
}

# latest_version prints the tag of the latest release, such as v0.3.0.
latest_version() {
  download "https://api.github.com/repos/$REPO/releases/latest" "$work/latest.json" ||
    fail "cannot read the latest release; set CDD_VERSION, such as CDD_VERSION=v0.3.0"
  tag=$(sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' "$work/latest.json" | head -n 1)
  [ -n "$tag" ] || fail "the latest release has no tag"
  echo "$tag"
}

# sha256_of prints the SHA-256 of file $1.
sha256_of() {
  if command -v sha256sum >/dev/null; then
    sha256sum "$1" | cut -d ' ' -f 1
  elif command -v shasum >/dev/null; then
    shasum -a 256 "$1" | cut -d ' ' -f 1
  elif command -v sha256 >/dev/null; then
    sha256 -q "$1"
  else
    fail "sha256sum, shasum or sha256 is required to verify the download"
  fi
}

# verify checks archive $1 against the checksums file $2.
verify() {
  expected=$(awk -v a="$(basename "$1")" '$2 == a { print $1 }' "$2")
  [ -n "$expected" ] || fail "the checksums file has no line for $(basename "$1")"
  [ "$(sha256_of "$1")" = "$expected" ] || fail "the checksum of $(basename "$1") does not match"
}

# install_binary extracts archive $1 and puts cdd in INSTALL_DIR.
install_binary() {
  mkdir -p "$work/extract" "$INSTALL_DIR"
  tar -xzf "$1" -C "$work/extract"
  [ -f "$work/extract/cdd" ] || fail "the archive has no cdd binary"
  cp "$work/extract/cdd" "$INSTALL_DIR/cdd.tmp"
  chmod 755 "$INSTALL_DIR/cdd.tmp"
  mv "$INSTALL_DIR/cdd.tmp" "$INSTALL_DIR/cdd"
}

warn_if_not_on_path() {
  case ":$PATH:" in
    *":$INSTALL_DIR:"*) ;;
    *) echo "Add $INSTALL_DIR to your PATH to run cdd by name." ;;
  esac
}

main() {
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  os=$(detect_os)
  arch=$(detect_arch)
  version=${CDD_VERSION:-}
  [ -n "$version" ] || version=$(latest_version)
  version="v${version#v}"
  number=${version#v}
  base_url=${CDD_DOWNLOAD_URL:-https://github.com/$REPO/releases/download/$version}
  archive="cdd_${number}_${os}_${arch}.tar.gz"
  echo "Installing cdd $version for $os/$arch into $INSTALL_DIR"
  download "$base_url/$archive" "$work/$archive" || fail "cannot download $base_url/$archive"
  download "$base_url/cdd_${number}_checksums.txt" "$work/checksums.txt" ||
    fail "cannot download the checksums of $version"
  verify "$work/$archive" "$work/checksums.txt"
  install_binary "$work/$archive"
  "$INSTALL_DIR/cdd" version
  warn_if_not_on_path
}

main
