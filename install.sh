#!/bin/sh
set -eu

fail() {
    printf 'hypehost-cli: %s\n' "$*" >&2
    exit 1
}

download() {
    url=$1
    output=$2

    if command -v curl >/dev/null 2>&1; then
        curl --disable --fail --silent --show-error --location \
            --proto '=https' --proto-redir '=https' --retry 2 --connect-timeout 15 \
            --max-time 180 --output "$output" "$url"
    elif command -v wget >/dev/null 2>&1; then
        wget -q -T 60 -O "$output" "$url"
    elif [ "$platform" = freebsd ] && command -v fetch >/dev/null 2>&1; then
        fetch -q -T 60 -o "$output" "$url"
    else
        fail 'install curl or wget to download the release'
    fi
}

checksum() {
    if command -v sha256sum >/dev/null 2>&1; then
        digest=$(sha256sum < "$1") || return 1
        printf '%s\n' "${digest%% *}"
    elif command -v sha256 >/dev/null 2>&1; then
        sha256 -q < "$1"
    else
        fail 'install sha256sum or sha256 to verify the download'
    fi
}

case "$(uname -s)" in
    Linux) platform=linux ;;
    FreeBSD) platform=freebsd ;;
    *) fail 'use install.sh on linux or freebsd, or install.ps1 on windows' ;;
esac

case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) fail 'unsupported architecture. use AMD64 or ARM64' ;;
esac

github_repo=jeskesolutions/hypehost-cli
repo="https://github.com/$github_repo"
version=${HYPEHOST_VERSION:-}
verify_provenance=${HYPEHOST_VERIFY_PROVENANCE:-0}
case "$verify_provenance" in
    0|1) ;;
    *) fail 'HYPEHOST_VERIFY_PROVENANCE must be 0 or 1' ;;
esac

if [ "$verify_provenance" = 1 ]; then
    command -v gh >/dev/null 2>&1 || fail 'install GitHub CLI to verify release provenance'

    # Resolve the tag once so the downloads and attestation use the same release.
    if [ -z "$version" ]; then
        version=$(gh release view --repo "$github_repo" --json tagName --jq .tagName) ||
            fail 'could not find a release tag for provenance verification'
        [ -n "$version" ] || fail 'release tag required for provenance verification'
    fi
fi

case "$version" in
    *[!a-zA-Z0-9.+-]*) fail 'invalid release tag in HYPEHOST_VERSION' ;;
    '') release="$repo/releases/latest/download" ;;
    *) release="$repo/releases/download/$version" ;;
esac

install_dir=${HYPEHOST_INSTALL_DIR:-${HOME:?set HOME or HYPEHOST_INSTALL_DIR}/.local/bin}
case "$install_dir" in
    /*) ;;
    *) install_dir="$PWD/$install_dir" ;;
esac

mkdir -p "$install_dir"
target="$install_dir/hypehost-cli"
[ ! -d "$target" ] || fail "installation path is a directory ($target)"

# Verify the staged binary on the destination filesystem before replacing the installed copy.
stage=$(mktemp -d "$install_dir/.hypehost-cli.XXXXXXXX")
trap 'rm -rf -- "$stage"' EXIT
trap 'exit 1' HUP INT TERM

asset="hypehost-cli_${platform}_${arch}"
download "$release/$asset" "$stage/$asset" || fail "could not download $asset from the GitHub release"
download "$release/checksums.txt" "$stage/checksums.txt" || fail 'could not download the release checksums'
expected=$(awk -v asset="$asset" '$2 == asset { print $1; exit }' "$stage/checksums.txt")
actual=$(checksum "$stage/$asset") || fail "could not calculate SHA-256 for $asset"
[ "$actual" = "$expected" ] || fail "SHA-256 verification failed for $asset"

if [ "$verify_provenance" = 1 ]; then
    gh attestation verify "$stage/$asset" --repo "$github_repo" \
        --signer-workflow "$github_repo/.github/workflows/ci.yml" \
        --source-ref "refs/tags/$version" --deny-self-hosted-runners ||
        fail "provenance verification failed for $asset"
fi

chmod 0755 "$stage/$asset"
mv -f -- "$stage/$asset" "$target"
printf 'installed %s\n' "$target"
