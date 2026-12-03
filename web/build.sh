#!/bin/sh
# Build the browser demo into a directory (default ./out), with TinyGo when it
# is installed and standard Go otherwise. With "itch" also zip it for itch.io.
#
#   ./build.sh [dir]          build into dir
#   ./build.sh itch [dir]     build, then dir/../termanim-itch.zip
set -eu
cd "$(dirname "$0")"

zip_it=""
if [ "${1:-}" = itch ]; then zip_it=1; shift; fi
out=${1:-out}
mkdir -p "$out"

if command -v tinygo >/dev/null 2>&1; then
	GOTOOLCHAIN=$(sh ../scripts/tinygo-toolchain.sh); export GOTOOLCHAIN
	tinygo build -target wasm -no-debug -opt=z -o "$out/termanim.wasm" ./term
	cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" "$out/wasm_exec.js"
else
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o "$out/termanim.wasm" ./term
	cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
fi
cp index.html "$out/index.html"

if [ -n "$zip_it" ]; then
	(cd "$out" && rm -f ../termanim-itch.zip && zip -qr9 ../termanim-itch.zip .)
fi
ls -l "$out"
