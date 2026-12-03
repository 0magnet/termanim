#!/bin/sh
# Builds the itch.io bundle in OUTDIR: the TinyGo build as the page, and the
# standard Go build beside it as go.html.
# usage: scripts/itch.sh OUTDIR
set -eu
out=$(realpath -m "${1:?usage: scripts/itch.sh OUTDIR}")
cd "$(dirname "$0")/.."

rm -rf "$out"
sh web/build.sh "$out" >/dev/null

mkdir -p "$out/go"
(cd web && GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o "$out/go/termanim.wasm" ./term)
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/go/wasm_exec.js"
sed -e 's#"wasm_exec.js"#"go/wasm_exec.js"#' -e 's#"termanim.wasm"#"go/termanim.wasm"#' \
	web/index.html >"$out/go.html"
