<p align="center">
  <a href="https://hypehost.com.br/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/assets/hypehost-wordmark.png">
      <img src="docs/assets/hypehost-mark.png" height="52" alt="HypeHost">
    </picture>
  </a>
</p>

<h1 align="center">HypeHost CLI</h1>

<p align="center">
  Manage your cloud servers and check bare metal servers, notifications, and support tickets from your terminal.
</p>

<p align="center">
  <a href="https://github.com/jeskesolutions/hypehost-cli/releases">releases</a>
  · Linux, FreeBSD, and Windows
  · zero telemetry
</p>

<p align="center">
  <a href="README.md">Português (Brasil)</a> · <strong>English</strong> · <a href="README.es.md">Español</a>
</p>

## installation

The installer downloads the AMD64 or ARM64 binary from the [latest stable release](https://github.com/jeskesolutions/hypehost-cli/releases/latest) and verifies its SHA-256 checksum before installing it.

### linux and freebsd

**with curl**

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh
```

**with wget**

```sh
wget -O- https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh
```

The installer puts the binary in `~/.local/bin`. Add this directory to your session's `PATH` and check your profile.

```sh
export PATH="$HOME/.local/bin:$PATH"
hypehost-cli me
```

### windows

In PowerShell, download the installer with `curl.exe` or `wget.exe`.

```powershell
curl.exe -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1 -o install.ps1
```

```powershell
wget.exe -O install.ps1 https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1
```

Run the installer and add the binary's directory to your session's `PATH`.

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
$env:Path = "$env:LOCALAPPDATA\hypehost-cli\bin;$env:Path"
hypehost-cli me
```

## updating

Run the following command to update the installed binary to the latest stable release.

```sh
hypehost-cli update
```

The command uses the public GitHub release and verifies the binary's SHA-256 checksum before installing it. You can run it before initial setup. Use `--return json` to read the result in scripts.

To also require the CI attestation, sign in with the [GitHub CLI](https://cli.github.com/) and run `HYPEHOST_VERIFY_PROVENANCE=1 hypehost-cli update` on Linux or FreeBSD. In PowerShell, set `$env:HYPEHOST_VERIFY_PROVENANCE = '1'` before running `hypehost-cli update`. On Windows, the previous executable may stay in `hypehost-cli.exe.update-backup` until the next replacement.

## first run

The first time you run the CLI in a terminal, it displays **initial setup** and guides you through the remaining steps.

1. Choose a language with the arrow keys and press `enter`.
2. When the CLI opens the [HypeHost tokens page](https://app.hypehost.com.br/user/api-tokens), create a token with the permissions you need and copy it.
3. Paste the token into the masked terminal prompt and press `enter` to finish.

## commands

Run `hypehost-cli` in a terminal to open the menu. Use the arrow keys to navigate, `enter` to open a group or select a command, and `esc` to go back. Fill in the arguments and options you need, then select **run**. Use `hypehost-cli --help` to view the list as text.

Before running an API command, the CLI calls `GET /api/client/v1/me` to verify the token. In a terminal, it greets you by name and announces the action. If the profile request fails, the CLI stops before running the action.

| command | result |
| --- | --- |
| `hypehost-cli me` | shows your name, email address, and the data available to your token. |
| `hypehost-cli cloud list` | lists your cloud servers. |
| `hypehost-cli cloud show a1b2c3d4` | shows details for a cloud server. |
| `hypehost-cli baremetal list` | lists your bare metal servers. |
| `hypehost-cli notifications list` | lists your unread notifications. |
| `hypehost-cli tickets list` | lists your support tickets. |
| `hypehost-cli config` | shows the configuration file location and saved preferences. |
| `hypehost-cli` | opens the interactive menu for commands and subcommands. |

Replace the example IDs with the IDs returned by the list commands. Use `--help` with any subcommand to see its arguments and options.

```sh
hypehost-cli cloud list --page 1 --per-page 15
hypehost-cli cloud metrics a1b2c3d4 --timeframe week
hypehost-cli tickets show 123
```

<details>
<summary>API command catalog</summary>

| group | subcommands |
| --- | --- |
| `notifications` | `list`, `read`, `read-all` |
| `cloud` | `list`, `show`, `power`, `hostname`, `volumes`, `activities`, `resources`, `metrics` |
| `cloud network` | `show`, `primary`, `reverse`, `bgp` |
| `cloud access` | `show`, `password`, `console` |
| `cloud reinstall` | `options`, `run` |
| `cloud firewall` | `show`, `create`, `batch`, `options`, `reorder`, `update`, `toggle`, `delete`, `flush` |
| `cloud rescue` | `show`, `enable`, `disable`, `execute` |
| `cloud backups` | `list`, `create`, `restore`, `restore-status`, `delete` |
| `baremetal` | `list`, `show`, `hardware` |
| `baremetal network` | `show`, `reverse` |
| `tickets` | `list`, `show` |

API v1 endpoint availability depends on the instance and the token's permissions. For operations with a JSON body, use `--body-file file.json` or `--body-file -` to read from stdin. Explicit flags override values in the file. Include `password` and `password_confirmation` in the JSON body to change the password or reinstall the system. When restoring a backup, `--confirm` authorizes overwriting the current data.

</details>

## output formats

By default, the CLI displays the banner and response as text. Use `--return` to write JSON, YAML, or TOML to stdout for redirection or piping.

```sh
hypehost-cli me --return json
hypehost-cli baremetal hardware b2c3d4e5 --return yaml
hypehost-cli notifications list --return toml
```

In TOML, the `data` key holds top-level lists and `null` fields are omitted. Text output formats sizes and rates for readability, such as `80 GiB` and `100 Mbit/s`. Structured output contains the numeric values from the API.

## configuration

On Linux and FreeBSD, the configuration file is `~/.config/hypehost-cli/config.toml` and respects `XDG_CONFIG_HOME`. On Windows, it lives at `%APPDATA%\hypehost-cli\config.toml`.

```sh
hypehost-cli config set --language en --return-type text
hypehost-cli config set --url https://app.hypehost.com.br/api/client
hypehost-cli config set --token
hypehost-cli config set --protect-token
```

The available languages are Brazilian Portuguese (`pt-BR`), Spanish (`es`), and English (`en`). The `--return` flag overrides the saved output format.

By default, the CLI saves the token as plaintext in `token`. The `--protect-token` option protects the saved token with a passphrase and stores the AES-256-GCM encrypted value in `token_encrypted`. Run `hypehost-cli config set --token --protect-token` to protect a new token as you save it. The CLI prompts for your passphrase to load a protected token. To return to plaintext storage, run `hypehost-cli config set --protect-token=false` and enter your current passphrase.

| variable | effect |
| --- | --- |
| `HYPEHOST_API_URL` | overrides the saved API base URL. |
| `HYPEHOST_API_TOKEN` | supplies a bearer token that takes precedence over the saved token. |
| `HYPEHOST_LANG` | overrides the saved language. |
| `HYPEHOST_CONFIG_PASSPHRASE` | supplies the passphrase to protect or unlock the token in scripts. |
| `HYPEHOST_DEBUG_LOG` | writes HTTP diagnostics to a separate file at the specified path. |

## logs and colors

In a terminal, errors appear in red, confirmations in green, warnings in yellow, and debug messages in magenta. Use `hypehost-cli me --debug` to view HTTP diagnostics on stderr. HTTP records contain the method, route pattern, status, duration, and result. Output from `--return` stays on stdout for scripts.

Enable file logging in the configuration to save command logs.

```sh
hypehost-cli config set --log-to-file
```

The CLI writes one JSON record per line to `~/.config/hypehost-cli/hypehost-cli.log` on Linux and FreeBSD, respecting `XDG_CONFIG_HOME`, and to `%APPDATA%\hypehost-cli\hypehost-cli.log` on Windows. With file logging enabled, `--debug` sends HTTP diagnostics to that file. To turn file logging off, run `hypehost-cli config set --log-to-file=false`.

### HTTP 403 from the API

When the API returns HTTP 403 for the saved token, the CLI removes that credential from the local configuration and displays the command to reactivate access in red. Save a valid token with `hypehost-cli config set --token` or use `--protect-token` to protect the new token with a passphrase. If the credential came from `HYPEHOST_API_TOKEN`, update that variable.

Run `hypehost-cli me --debug` to see the request status and result. The `cloudflare_challenge` result indicates that Cloudflare returned a browser challenge in place of the API response. The zone administrator can find the event for `/api/client/v1/me` in Security Events and review the challenge policy for API traffic. [How Cloudflare identifies challenge responses](https://developers.cloudflare.com/cloudflare-challenges/challenge-types/challenge-pages/detect-response/)

## version and provenance

Set `HYPEHOST_VERSION` to choose a published tag and `HYPEHOST_INSTALL_DIR` to set the installation directory. The PowerShell installer also accepts `-Version` and `-InstallDir`.

To verify the installer before running it, download the file for a specific tag and verify its attestation with the authenticated [GitHub CLI](https://cli.github.com/). Replace `v0.1.0` in the example with a published tag. Setting `HYPEHOST_VERIFY_PROVENANCE=1` also requires an attestation for the binary before installation.

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/download/v0.1.0/install.sh -o install.sh &&
  gh attestation verify ./install.sh --repo jeskesolutions/hypehost-cli \
    --signer-workflow jeskesolutions/hypehost-cli/.github/workflows/ci.yml \
    --source-ref refs/tags/v0.1.0 --deny-self-hosted-runners &&
  HYPEHOST_VERSION=v0.1.0 HYPEHOST_VERIFY_PROVENANCE=1 sh ./install.sh
```

On Windows, verify `install.ps1` and set `$env:HYPEHOST_VERIFY_PROVENANCE = '1'` before running the installer. Use the same tag for verification and installation.

## development

To build from source, install [Go 1.27 or later](https://go.dev/dl/).

```sh
git clone https://github.com/jeskesolutions/hypehost-cli.git
cd hypehost-cli
go build -o hypehost-cli .
./hypehost-cli me
```

On Windows, build with `go build -o hypehost-cli.exe .` and run `.\hypehost-cli.exe me`.

```sh
goimports -w -local github.com/jeskesolutions/hypehost-cli main.go internal pkg
golangci-lint run ./...
go test ./...
```

The executable embeds the TOML catalogs from [`internal/i18n/locales`](internal/i18n/locales). The reusable error categories live in [`pkg/errors`](pkg/errors). See [`AGENTS.md`](AGENTS.md) for the project guidelines.

[CI](.github/workflows/ci.yml) runs tests on Linux and Windows, builds all six binaries, and attests the artifacts. The [release workflow](.github/workflows/release.yml) publishes the binaries, installers, license, and `checksums.txt` for tags on commits from `main`. Tags with a suffix, such as `v0.1.0-rc.1`, produce prereleases.

## license

[Apache License 2.0](LICENSE).
