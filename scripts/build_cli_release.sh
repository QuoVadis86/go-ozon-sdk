#!/usr/bin/env bash
set -euo pipefail

version=${1:-}
if [[ ! $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "usage: build_cli_release.sh vMAJOR.MINOR.PATCH" >&2
  exit 1
fi

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo_root"
release_dir="$repo_root/dist/$version"
mkdir -p "$release_dir"
build_dir=$(mktemp -d)
trap 'rm -rf "$build_dir"' EXIT

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  target_os=${target%/*}
  target_arch=${target#*/}
  archive_name="ozon-$version-$target_os-$target_arch"
  if [[ $target_os == windows ]]; then
    CGO_ENABLED=0 GOOS=$target_os GOARCH=$target_arch go build -trimpath -ldflags="-s -w -X main.version=$version" -o "$build_dir/ozon.exe" ./cmd/ozon
    zip -q -j "$release_dir/$archive_name.zip" "$build_dir/ozon.exe"
  else
    CGO_ENABLED=0 GOOS=$target_os GOARCH=$target_arch go build -trimpath -ldflags="-s -w -X main.version=$version" -o "$build_dir/ozon" ./cmd/ozon
    tar -C "$build_dir" -czf "$release_dir/$archive_name.tar.gz" ozon
  fi
done

if command -v sha256sum >/dev/null 2>&1; then
  (cd "$release_dir" && sha256sum ./*.tar.gz ./*.zip > checksums.txt)
else
  (cd "$release_dir" && shasum -a 256 ./*.tar.gz ./*.zip > checksums.txt)
fi
