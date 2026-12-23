#!/bin/bash
set -euo pipefail
version=$(cat VERSION)
mkdir -p dist
python3 tools/sprout.py
export GO111MODULE=on
go test ./play ./studio
bash tools/mac.sh
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
go vet desktop_windows.go
go build -buildvcs=false -trimpath -ldflags="-X main.version=$version -H windowsgui -s -w" -o dist/PanePals-windows-x64.exe desktop_windows.go
sed "s/@VERSION@/$version/g" panepals.py > dist/panepals.py
python3 -m py_compile dist/panepals.py
python3 tools/test_walk.py
cp dist/panepals.py install-linux.sh .build/
GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o .build/Stage-linux-x64 ./studio
COPYFILE_DISABLE=1 tar --uid 0 --gid 0 --uname root --gname root -C .build -czf dist/PanePals-linux.tar.gz panepals.py install-linux.sh Stage-linux-x64 sprout/{pet.json,{0..23}.png}
