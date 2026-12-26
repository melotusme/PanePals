#!/bin/bash
# Headless checks only. No app launch, signing, packaging or publishing.
set -euo pipefail
cd "$(dirname "$0")/.."
export GO111MODULE=on GOWORK=off CGO_ENABLED=0
unset PANEPALS_PROP_DIR GOOS GOARCH PYTHONOPTIMIZE

python3 tools/check_sources.py
case "${1:-test}" in
  setup) go mod download ;;
  test) ;;
  *) echo "Usage: bash tools/cloud.sh [setup|test]" >&2; exit 2 ;;
esac
export GOPROXY=off GOFLAGS=-mod=readonly
go mod verify

# Keep the preloaded Go cache, but isolate user settings and local artwork.
export GOMODCACHE="$(go env GOMODCACHE)"
export GOCACHE="$(go env GOCACHE)"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export HOME="$work" LOCALAPPDATA="$work" PYTHONPYCACHEPREFIX="$work/pycache"
go test ./play ./studio
python3 -m py_compile panepals.py
python3 tools/test_walk.py
GOOS=windows GOARCH=amd64 go vet desktop_windows.go
GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-X main.version=$(cat VERSION) -H windowsgui -s -w" -o "$work/PanePals.exe" desktop_windows.go
GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -o "$work/Stage" ./studio
echo "PanePals headless checks passed"
