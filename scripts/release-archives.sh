#!/usr/bin/env bash
# Builds the release archives of ai-dev into a directory, reproducibly, and
# writes their SHA256SUMS (Feature 020, research R-14). release.yml runs it
# for a tag; ci.yml runs it twice for a fake tag and compares the results.
#
#   scripts/release-archives.sh <version> <epoch> <dist-dir>
#
# version is the tag (vMAJOR.MINOR.PATCH, or v0.0.0 for the dry run), epoch
# the commit time in seconds, which dates every entry. It needs GNU tar,
# gzip and Info-ZIP zip, as on ubuntu-latest, and builds with no cgo and
# trimmed paths.
#
# macOS and Linux: ai-dev_<version>_<os>_<arch>.tar.gz, entries sorted,
# numeric owner 0, gzip without a timestamp (as before Feature 020).
# Windows: ai-dev_<version>_windows_<arch>.zip holding ai-dev.exe, LICENSE,
# README.md and CHANGELOG.md, with fixed modes, every file dated at the
# epoch in UTC, no extra fields (-X) and no directory entries (-D), and the
# names in byte order.
set -euo pipefail

if [ "$#" -ne 3 ]; then
  echo "usage: $0 <version> <epoch> <dist-dir>" >&2
  exit 2
fi
version=$1 epoch=$2 dist=$3
[[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "version $version is not vMAJOR.MINOR.PATCH" >&2; exit 2; }
[[ "$epoch" =~ ^[0-9]+$ ]] || { echo "epoch $epoch is not a number of seconds" >&2; exit 2; }

stage_root="$(mktemp -d)"
trap 'rm -rf "$stage_root"' EXIT
mkdir -p "$dist"
ldflags="-s -w -X github.com/germanmunozs/ai-dev/internal/version.Version=$version"

for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64; do
  os="${target%/*}" arch="${target#*/}"
  stage="$stage_root/$os-$arch"
  mkdir -p "$stage"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "$ldflags" -o "$stage/ai-dev" ./cmd/ai-dev
  cp LICENSE README.md CHANGELOG.md "$stage/"
  tar --sort=name --mtime="@$epoch" --owner=0 --group=0 --numeric-owner \
    -C "$stage" -cf - ai-dev LICENSE README.md CHANGELOG.md \
    | gzip -n -9 > "$dist/ai-dev_${version}_${os}_${arch}.tar.gz"
done

stamp="$(TZ=UTC date -d "@$epoch" +%Y%m%d%H%M.%S)"
for arch in amd64 arm64; do
  stage="$stage_root/windows-$arch"
  mkdir -p "$stage"
  CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -trimpath -ldflags "$ldflags" -o "$stage/ai-dev.exe" ./cmd/ai-dev
  cp LICENSE README.md CHANGELOG.md "$stage/"
  chmod 0644 "$stage"/*
  chmod 0755 "$stage/ai-dev.exe"
  TZ=UTC touch -t "$stamp" "$stage"/*
  archive="$(cd "$dist" && pwd)/ai-dev_${version}_windows_${arch}.zip"
  rm -f "$archive"
  (cd "$stage" && LC_ALL=C ls | LC_ALL=C sort | TZ=UTC zip -q -X -9 -D "$archive" -@)
done

(cd "$dist" && sha256sum ai-dev_*.tar.gz ai-dev_*.zip > SHA256SUMS && cat SHA256SUMS)
