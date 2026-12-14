#!/bin/sh
set -eu
src=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
go=$1
version=$2
work=$(mktemp -d /tmp/wastepackage.XXXXXXXX)
trap 'rm -rf "$work"' EXIT
mkdir "$work/terminal"
for lane in first second; do
    root=$work/$lane
    mkdir -p "$root/src" "$root/out" "$root/home"
    cp "$src/main.go" "$src/go.mod" "$root/src/"
    (
        cd "$root/src"
        sha256sum --quiet -c "$src/inputs.sha256"
        go_local() {
            env -i PATH=/usr/bin:/bin HOME="$root/home" GOCACHE="$root/cache" \
                GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local GOPROXY=off \
                GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
                GOTELEMETRY=off "$go" "$@"
        }
        test "$(go_local env GOVERSION)" = "$version"
        go_local build -mod=readonly -trimpath -buildvcs=false -o "$root/out/wastepackage" .
    )
done
cmp "$work/first/out/wastepackage" "$work/second/out/wastepackage"
cd "$work/terminal"
sh "$src/terminal_test.sh" "$work/first/out/wastepackage"
