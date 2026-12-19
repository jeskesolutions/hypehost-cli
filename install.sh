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

quote_shell_path() {
    case "$shell_name" in
        fish)
            escaped_path=$(printf '%s' "$1" | sed -e 's/\\/\\\\/g' -e "s/'/\\\\'/g")
            ;;
        csh|tcsh)
            escaped_path=$(printf '%s' "$1" | sed -e 's/!/\\!/g' -e "s/'/'\\\\''/g")
            ;;
        *)
            escaped_path=$(printf '%s' "$1" | sed "s/'/'\\\\''/g")
            ;;
    esac

    printf "'%s'" "$escaped_path"
}

configure_path() {
    if [ -z "${HOME:-}" ]; then
        printf 'hypehost-cli: add %s to PATH\n' "$install_dir" >&2
        return
    fi

    case "$install_dir" in
        *:*|*'
'*) fail 'the installation path cannot be added to PATH because it contains a colon or newline' ;;
    esac

    shell_name=${SHELL:-sh}
    shell_name=${shell_name##*/}
    login_shell=0

    # In a terminal pipeline, sh is the installer, and its parent is usually
    # the interactive shell. SHELL is the fallback for noninteractive runs.
    if { [ -t 1 ] || [ -t 2 ]; } && [ -n "${PPID:-}" ]; then
        parent_command=$(ps -p "$PPID" -o args= 2>/dev/null) || parent_command=
        parent_shell=${parent_command%% *}
        parent_shell=${parent_shell##*/}

        case "${parent_shell#-}" in
            bash|zsh|fish|csh|tcsh|sh|dash|ash|ksh|mksh)
                shell_name=${parent_shell#-}
                case "$parent_shell $parent_command " in
                    -*|*" --login "*|*" -l "*|*" -il "*|*" -li "*) login_shell=1 ;;
                esac
                ;;
        esac
    fi

    reload=source
    case "$shell_name" in
        bash)
            rc_file="$HOME/.bashrc"

            if [ "$login_shell" = 1 ]; then
                for rc_file in "$HOME/.bash_profile" "$HOME/.bash_login" "$HOME/.profile"; do
                    [ ! -r "$rc_file" ] || break
                done
            fi
            ;;
        zsh) rc_file="${ZDOTDIR:-$HOME}/.zshrc" ;;
        fish) rc_file="${XDG_CONFIG_HOME:-$HOME/.config}/fish/config.fish" ;;
        csh|tcsh)
            rc_file="$HOME/.cshrc"

            if [ "$shell_name" = tcsh ] && [ -f "$HOME/.tcshrc" ]; then
                rc_file="$HOME/.tcshrc"
            fi
            ;;
        sh|dash|ash|ksh|mksh)
            reload=.
            rc_file="$HOME/.profile"

            # Resolve common literal HOME references without evaluating ENV.
            # shellcheck disable=SC2016
            case "${ENV:-}" in
                /*) rc_file=$ENV ;;
                '$HOME/'*) rc_file="$HOME/${ENV#'$HOME/'}" ;;
                '${HOME}/'*) rc_file="$HOME/${ENV#'${HOME}/'}" ;;
            esac
            ;;
        *)
            printf 'hypehost-cli: add %s to PATH for %s\n' "$install_dir" "$shell_name" >&2
            return
            ;;
    esac

    quoted_dir=$(quote_shell_path "$install_dir")
    marker="# hypehost-cli PATH $quoted_dir"

    if [ ! -f "$rc_file" ] || ! grep -Fqx -e "$marker" "$rc_file"; then
        case "$shell_name" in
            fish)
                entry=$(printf "if not contains -- %s \$PATH; set -gx PATH %s \$PATH; end" "$quoted_dir" "$quoted_dir")
                ;;
            csh|tcsh)
                entry=$(printf '%s\n' \
                    'set hypehost_cli_path_present = 0' \
                    "foreach hypehost_cli_path_entry ( \$path:q )" \
                    "    if ( \"\$hypehost_cli_path_entry\" == $quoted_dir ) set hypehost_cli_path_present = 1" \
                    'end' \
                    "if ( ! \$hypehost_cli_path_present ) set path = ( $quoted_dir \$path:q )" \
                    'unset hypehost_cli_path_entry hypehost_cli_path_present')
                ;;
            *)
                # shellcheck disable=SC2016
                entry=$(printf 'case ":${PATH-}:" in *:%s:*) ;; *) export PATH=%s${PATH:+:"$PATH"} ;; esac' "$quoted_dir" "$quoted_dir")
                ;;
        esac

        mkdir -p "${rc_file%/*}" || fail 'could not create the shell configuration directory'
        printf '\n%s\n%s\n' "$marker" "$entry" >> "$rc_file" || fail "could not update $rc_file"
    fi

    printf '%s %s\n' "$reload" "$(quote_shell_path "$rc_file")"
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
configure_path
