#!/bin/sh
# Builds the two programs. Reproducible: same source and Go version, same files.
set -eu
cd "$(dirname "$0")"
mkdir -p dist
for c in cluckbox cluckprobe; do
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-s -w" -o "dist/$c.exe" "./cmd/$c"
done
(cd dist && sha256sum cluckbox.exe cluckprobe.exe > SHA256SUMS && cat SHA256SUMS)
