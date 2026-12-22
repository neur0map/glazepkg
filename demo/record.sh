#!/bin/sh
# Record the README demos: needs docker and vhs. Usage: demo/record.sh [name...]
set -e
cd "$(dirname "$0")/.."
box=$(mktemp -d)
trap 'rm -rf "$box"' EXIT
CGO_ENABLED=0 go build -ldflags "-X main.version=$(git describe --tags --abbrev=0)" -o "$box/gpk" ./cmd/gpk
cp demo/Dockerfile "$box/"
docker build -q -t gpk-demo "$box"
[ $# -gt 0 ] || set -- browse install upgrade mark undo
for name; do vhs "demo/$name.tape"; done
