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

### Linux and FreeBSD

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh
```

With `wget`, use `wget -O- https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh`.

The installer adds the binary directory to `PATH` in your shell configuration. Run the command it prints or reopen your terminal.

### Windows (PowerShell)

```powershell
curl.exe -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1 -o install.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
$env:Path = "$env:LOCALAPPDATA\hypehost-cli\bin;$env:Path"
```

## usage

Run `hypehost-cli` to open the menu. On your first run, choose a language, create a token with the permissions you need, and paste it into the terminal. [HypeHost tokens page](https://app.hypehost.com.br/user/api-tokens)

Results appear in the same screen. Use the arrow keys to scroll and `Esc` to return to the command list. Press `Enter` on an empty service field to choose a Cloud or Bare Metal service, or type its ID directly.

```sh
hypehost-cli me
hypehost-cli cloud list
hypehost-cli baremetal list
hypehost-cli notifications list
hypehost-cli tickets list
```

Service, notification, firewall rule, backup, restore, and ticket IDs use the 8 hexadecimal characters in the first group of a UUIDv4, as in `hypehost-cli cloud show a1b2c3d4`.

Use `hypehost-cli --help` to list commands or add `--help` to a subcommand for details. Run `hypehost-cli update` to update the binary. For structured output, use `--return json`, `--return yaml`, or `--return toml`. Failures return `error.message` and include `error.http_status` when an HTTP status is available.

Run `hypehost-cli uninstall` to remove the CLI executable. Your token and preferences are kept for a future installation.

## configuration

`hypehost-cli config` shows your preferences and the config file location. The `HYPEHOST_API_URL`, `HYPEHOST_API_TOKEN`, and `HYPEHOST_LANG` environment variables override saved settings.

The CLI saves the token in plaintext by default. Use `hypehost-cli config set --token` to replace it or `hypehost-cli config set --protect-token` to protect it with a passphrase.

Use `--debug` for HTTP diagnostics. Run `hypehost-cli config set --log-to-file` to save logs in the configuration directory.

## development

With Go 1.27 or later, run `go build .` to build and `go test ./...` to run the tests. Run the compiled executable directly to check CLI messages and exit codes. [Project guidelines](AGENTS.md)

## license

[Apache License 2.0](LICENSE).
