#!/bin/bash
set -euo pipefail
export GO111MODULE=on
app=.build/PanePals.app
version=$(cat VERSION)
rm -rf "$app"
mkdir -p "$app/Contents/"{MacOS,Resources,Helpers} dist
sed "s/VERSION/$version/g" Sources/Info.plist > "$app/Contents/Info.plist"
for arch in arm64 x86_64; do
  target=$arch
  if [[ "$arch" == x86_64 ]]; then target=amd64; fi
  CGO_ENABLED=0 GOOS=darwin GOARCH=$target go build -buildvcs=false -trimpath -ldflags="-s -w" -o ".build/stage-$arch" ./studio
  swiftc -O -enable-bare-slash-regex -file-prefix-map "$PWD"=. -target "$arch-apple-macos13.0" Sources/*.swift -o ".build/$arch"
done
lipo -create .build/{arm64,x86_64} -output "$app/Contents/MacOS/PanePals"
lipo -create .build/stage-{arm64,x86_64} -output "$app/Contents/Helpers/Stage"
codesign -f -s - --timestamp=none "$app/Contents/Helpers/Stage"
go run ./studio duets > "$app/Contents/Resources/Duets.json"
go run ./studio sizes > "$app/Contents/Resources/StageSizes.json"
cp THIRD_PARTY.md "$app/Contents/Resources/"
strip -x "$app/Contents/MacOS/PanePals"
codesign -f -s - --timestamp=none "$app"
codesign --verify --deep --strict "$app"
"$app/Contents/MacOS/PanePals" --verify-default
"$app/Contents/MacOS/PanePals" --verify
rm -f dist/PanePals-macOS.zip
(cd .build && COPYFILE_DISABLE=1 zip -Xqr ../dist/PanePals-macOS.zip PanePals.app)
