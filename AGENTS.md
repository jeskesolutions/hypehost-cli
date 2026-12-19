# HypeHost CLI repository guide

## Go development

- Use the Go version declared in `go.mod`. Consult the Go skills in `~/.agents/skills`. For command changes, read `golang-cli` and `golang-spf13-cobra`. For credential or HTTP transport changes, read `golang-security` and `golang-error-handling`.
- Before working with a library, framework, SDK, API, CLI tool, or cloud service, resolve its ID in Context7 and query the relevant topic for the version used here. Use a supplied exact Context7 ID directly. Consult the official documentation if Context7 is unavailable. For code-only refactors, use the local source and tests.
- Use ASCII hyphens (`-`) for dashes in documentation, comments, and CLI messages. Separate control blocks and final returns from surrounding steps with a blank line. Write GoDoc for exported declarations and explain internal decisions that affect maintenance.
- Use `internal/errors` for shared error categories. Preserve wrapped causes so callers can use `errors.Is` and `errors.As`.

## Commands and terminal output

- Register API commands in `internal/cli/catalog.go` and reuse the existing argument and body validation. Resource IDs use the first eight hexadecimal characters of a UUIDv4.
- Use Bubble Tea for terminal output and interactive input. Keep selections, prompts, and results in the active Bubble Tea program when a command runs from the menu. Show the ASCII banner before human-readable content.
- For JSON, YAML, and TOML output, omit the ASCII banner from the terminal and the document. Reserve stdout for the requested document and send prompts and diagnostics to stderr when applicable.
- Escape terminal control characters in API data and error text at the display boundary. Use format-specific escapes in structured output to preserve the values a parser reads.
- Write CLI messages in lowercase with uppercase technical acronyms such as CPU, DNS, HTTP, and JSON. For every message change, update the embedded `pt-BR`, `en`, and `es` TOML catalogs in `internal/i18n/locales`. Match placeholder counts and argument order to the Go call sites.

## API access and configuration

- Reuse `internal/api` for HTTP requests. Preserve bearer authentication, the request timeout, the versioned user agent, and no-cache directives. Verify the credential with `/me` before API actions and render the localized greeting through the existing command flow.
- Limit HTTP diagnostics to the method, route template, status, duration, and result. Keep the CLI telemetry-free.
- Use `internal/config` for platform-specific settings paths, locked writes, and token storage. Store tokens in plain text by default and use password protection when configured. Preserve the `HYPEHOST_API_URL`, `HYPEHOST_API_TOKEN`, and `HYPEHOST_LANG` overrides and the precedence of `--return` over the saved output format.
- Use the existing credential rejection flow to clear matching saved credentials and display reactivation instructions. If the service list returns HTTP 403, recheck `/me` before treating it as a credential rejection.

## Verification

- Pass the changed Go files to `goimports -w -local github.com/jeskesolutions/hypehost-cli`.
- Run the Go tests and lint checks before finishing a code change.

  ```sh
  go test ./...
  golangci-lint run ./...
  ```

- Exercise terminal, browser, and filesystem changes on Linux and verify that they build for Windows. Use the build matrix and installer checks in `.github/workflows/ci.yml` when changing platform support.
- Use temporary configuration directories and synthetic credentials in tests. When command usage changes, update and run the relevant examples in `README.md`, `README.en.md`, and `README.es.md`.

## Release automation

- Use `.github/workflows/ci.yml` and `.github/workflows/release.yml` for build targets, artifact names, and publication. Keep GitHub Actions pinned to full commit SHAs, define write permissions at job level, and reserve `contents: write` for the publish job.
- Preserve module verification, binary scans, artifact identity, and checksum validation in the release pipeline. Keep installer and updater verification aligned with the artifacts produced by CI.
