#requires -Version 5.1
param(
    [string]$Version = $env:HYPEHOST_VERSION,
    [string]$InstallDir = $env:HYPEHOST_INSTALL_DIR
)

$ErrorActionPreference = 'Stop'

function Get-ReleaseFile {
    param([string]$Uri, [string]$Destination)

    $curl = Get-Command curl.exe -CommandType Application -ErrorAction SilentlyContinue

    if ($curl) {
        & $curl.Source --disable --fail --silent --show-error --location --proto '=https' `
            --proto-redir '=https' --retry 2 --connect-timeout 15 --max-time 180 --output $Destination $Uri
    } else {
        $wget = Get-Command wget.exe -CommandType Application -ErrorAction SilentlyContinue

        if ($wget) {
            & $wget.Source -q -T 60 -O $Destination $Uri
        } else {
            $ProgressPreference = 'SilentlyContinue'
            Invoke-WebRequest -UseBasicParsing -Uri $Uri -OutFile $Destination -TimeoutSec 180

            # Invoke-WebRequest reports failures as PowerShell errors.
            return
        }
    }

    if ($LASTEXITCODE -ne 0) {
        throw "could not download $Uri"
    }
}

if ($env:OS -ne 'Windows_NT') {
    throw 'use install.sh on linux or freebsd'
}

$nativeArch = $env:PROCESSOR_ARCHITEW6432

if (-not $nativeArch) {
    $nativeArch = $env:PROCESSOR_ARCHITECTURE
}

$arch = switch ($nativeArch) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw 'unsupported architecture. use AMD64 or ARM64' }
}

$githubRepo = 'jeskesolutions/hypehost-cli'
$repo = "https://github.com/$githubRepo"

if ($env:HYPEHOST_VERIFY_PROVENANCE -and $env:HYPEHOST_VERIFY_PROVENANCE -notin @('0', '1')) {
    throw 'HYPEHOST_VERIFY_PROVENANCE must be 0 or 1'
}

$verifyProvenance = $env:HYPEHOST_VERIFY_PROVENANCE -eq '1'

if ($verifyProvenance) {
    $gh = Get-Command gh.exe -CommandType Application -ErrorAction SilentlyContinue

    if (-not $gh) {
        throw 'install GitHub CLI to verify release provenance'
    }

    # Resolve the tag once so the downloads and attestation use the same release.
    if (-not $Version) {
        $Version = & $gh.Source release view --repo $githubRepo --json tagName --jq .tagName

        if ($LASTEXITCODE -ne 0 -or -not $Version) {
            throw 'could not find a release tag for provenance verification'
        }
    }
}

if ($Version) {
    if ($Version -cnotmatch '\A[a-zA-Z0-9.+-]+\z') {
        throw 'invalid release tag'
    }

    $release = "$repo/releases/download/$Version"
} else {
    $release = "$repo/releases/latest/download"
}

if (-not $InstallDir) {
    $InstallDir = Join-Path $env:LOCALAPPDATA 'hypehost-cli\bin'
}

$InstallDir = [IO.Path]::GetFullPath($InstallDir)
[void][IO.Directory]::CreateDirectory($InstallDir)
$target = Join-Path $InstallDir 'hypehost-cli.exe'

# Stage the download on the destination volume for an atomic update.
$stage = Join-Path $InstallDir ('.hypehost-cli-' + [Guid]::NewGuid().ToString('N'))
[void][IO.Directory]::CreateDirectory($stage)
try {
    $asset = "hypehost-cli_windows_${arch}.exe"
    $binary = Join-Path $stage $asset
    $manifest = Join-Path $stage 'checksums.txt'
    Get-ReleaseFile -Uri "$release/$asset" -Destination $binary
    Get-ReleaseFile -Uri "$release/checksums.txt" -Destination $manifest

    $pattern = '(?m)^([0-9a-f]{64}) [ *]' + [regex]::Escape($asset) + '\r?$'
    $expected = [regex]::Match([IO.File]::ReadAllText($manifest), $pattern)
    $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath $binary).Hash

    if (-not $expected.Success -or $actual -ne $expected.Groups[1].Value) {
        throw "SHA-256 verification failed for $asset"
    }

    if ($verifyProvenance) {
        & $gh.Source attestation verify $binary --repo $githubRepo `
            --signer-workflow "$githubRepo/.github/workflows/ci.yml" `
            --source-ref "refs/tags/$Version" --deny-self-hosted-runners

        if ($LASTEXITCODE -ne 0) {
            throw "provenance verification failed for $asset"
        }
    }

    if ([IO.File]::Exists($target)) {
        [IO.File]::Replace($binary, $target, [NullString]::Value)
    } else {
        [IO.File]::Move($binary, $target)
    }

    Write-Output "installed $target"
} finally {
    Remove-Item -LiteralPath $stage -Recurse -Force
}
