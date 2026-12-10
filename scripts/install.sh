#!/bin/sh
set -eu

repo='QuoVadis86/go-ozon-sdk'
latest_url="https://github.com/$repo/releases/latest"

fail() {
  printf 'ozon install: %s\n' "$1" >&2
  exit 1
}

command -v curl >/dev/null 2>&1 || fail 'curl is required'
command -v tar >/dev/null 2>&1 || fail 'tar is required'

case "$(uname -s)" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) fail 'only macOS and Linux are supported by this script; use install.ps1 on Windows' ;;
esac
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) fail 'unsupported CPU architecture' ;;
esac

if command -v sha256sum >/dev/null 2>&1; then
  hash_command=sha256sum
elif command -v shasum >/dev/null 2>&1; then
  hash_command=shasum
else
  fail 'sha256sum or shasum is required'
fi

release_url=$(curl -fsSL --connect-timeout 20 --max-time 300 -o /dev/null -w '%{url_effective}' "$latest_url") || fail 'could not find the latest release'
case "$release_url" in
  "https://github.com/$repo/releases/tag/"*) tag=${release_url##*/} ;;
  *) fail 'unexpected latest release URL' ;;
esac
printf '%s\n' "$tag" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || fail 'invalid release version'

archive="ozon-$tag-$os-$arch.tar.gz"
download_url="https://github.com/$repo/releases/download/$tag"
work_dir=$(mktemp -d) || fail 'could not create a temporary directory'
trap 'rm -rf "$work_dir"' EXIT HUP INT TERM

curl -fsSL --connect-timeout 20 --max-time 300 "$download_url/checksums.txt" -o "$work_dir/checksums.txt" || fail 'could not download checksums'
curl -fsSL --connect-timeout 20 --max-time 300 "$download_url/$archive" -o "$work_dir/$archive" || fail "could not download $archive"

expected=$(awk -v name="$archive" '
  {
    file=$2
    sub(/^\*/, "", file)
    sub(/^\.\//, "", file)
    if (file == name) {
      count++
      hash=$1
    }
  }
  END { if (count == 1) print hash }
' "$work_dir/checksums.txt")
printf '%s\n' "$expected" | grep -Eq '^[0-9a-fA-F]{64}$' || fail "missing or invalid checksum for $archive"
if [ "$hash_command" = sha256sum ]; then
  actual=$(sha256sum "$work_dir/$archive" | awk '{print $1}')
else
  actual=$(shasum -a 256 "$work_dir/$archive" | awk '{print $1}')
fi
[ "$actual" = "$expected" ] || fail "SHA-256 checksum mismatch for $archive"

entries=$(tar -tzf "$work_dir/$archive") || fail 'invalid release archive'
[ "$entries" = ozon ] || fail 'release archive must contain only ozon'
tar -xzf "$work_dir/$archive" -C "$work_dir" ozon || fail 'could not extract ozon'
[ -f "$work_dir/ozon" ] && [ ! -L "$work_dir/ozon" ] || fail 'release archive does not contain a regular ozon binary'

install_dir=${OZON_INSTALL_DIR:-"$HOME/.local/bin"}
mkdir -p "$install_dir" || fail "could not create $install_dir"
install_dir=$(cd "$install_dir" && pwd -P)
staged="$install_dir/.ozon-install-$$"
trap 'rm -f "$staged"; rm -rf "$work_dir"' EXIT HUP INT TERM
cp "$work_dir/ozon" "$staged" || fail 'could not stage ozon'
chmod 755 "$staged" || fail 'could not make ozon executable'
mv -f "$staged" "$install_dir/ozon" || fail "could not install ozon in $install_dir"

printf 'Installed ozon %s to %s/ozon\n' "$tag" "$install_dir"
case ":$PATH:" in
  *":$install_dir:"*) ;;
  *)
    if [ -z "${OZON_INSTALL_DIR:-}" ]; then
      case "${SHELL##*/}" in
        zsh) profile="$HOME/.zshrc" ;;
        bash) profile="$HOME/.bashrc" ;;
        *) profile="$HOME/.profile" ;;
      esac
      path_line='export PATH="$HOME/.local/bin:$PATH"'
      if [ ! -f "$profile" ] || ! grep -Fqx "$path_line" "$profile"; then
        printf '\n%s\n' "$path_line" >> "$profile" || fail "could not update $profile"
      fi
      printf 'Added ~/.local/bin to PATH in %s. Open a new terminal, or run: %s\n' "$profile" "$path_line"
    else
      printf 'Add %s to PATH to run ozon from any directory.\n' "$install_dir"
    fi
    ;;
esac
