#!/bin/sh
set -eu

version=1.27.5
case "$(uname -s)-$(uname -m)" in
    Linux-x86_64)
        arch=amd64
        sha256=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
        ;;
    Linux-aarch64|Linux-arm64)
        arch=arm64
        sha256=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb
        ;;
    *)
        echo "Automatic Go installation supports Linux x86-64 and ARM64. Install Go 1.23 or later and run make init again." >&2
        exit 1
        ;;
esac

mkdir -p .local
tmp=$(mktemp -d .local/go-install.XXXXXX)
trap 'rm -r "$tmp"' EXIT

echo "Installing Go $version for Linux $arch in .local/go"
curl -fsSL --retry 3 "https://go.dev/dl/go$version.linux-$arch.tar.gz" -o "$tmp/go.tar.gz"
printf '%s  %s\n' "$sha256" "$tmp/go.tar.gz" | sha256sum -c -
tar -xzf "$tmp/go.tar.gz" -C "$tmp"
mv -T "$tmp/go" .local/go
