#Requires -Version 5.1
<#
.SYNOPSIS
    Logbook developer bootstrap for Windows.

.DESCRIPTION
    Installs missing dependencies (Go, Node.js, WebView2 runtime), builds the
    Wails desktop app, and launches it. Idempotent: every step is a no-op when
    already satisfied, so re-run after pulling changes to rebuild and relaunch.

    The build uses the pure-Go SQLite fallback (CGO_ENABLED=0) so no MinGW
    toolchain is required; the Wails Windows backend does not need CGO.

.PARAMETER NoRun
    Set up and build without launching the app.

.PARAMETER Clean
    Remove build artifacts before building.

.EXAMPLE
    .\scripts\install.ps1

.EXAMPLE
    .\scripts\install.ps1 -NoRun -Clean
#>
[CmdletBinding()]
param(
    [switch]$NoRun,
    [switch]$Clean
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$RepoRoot = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
$RequiredGo = [version]'1.26'

function Test-Command {
    param([Parameter(Mandatory)][string]$Name)
    return [bool](Get-Command $Name -ErrorAction SilentlyContinue)
}

function Write-Step {
    param([Parameter(Mandatory)][string]$Message)
    Write-Host "==> $Message"
}

function Update-SessionPath {
    $machine = [Environment]::GetEnvironmentVariable('Path', 'Machine')
    $user = [Environment]::GetEnvironmentVariable('Path', 'User')
    $env:Path = "$machine;$user"
}

function Assert-Winget {
    if (-not (Test-Command -Name 'winget')) {
        throw 'winget is not available. Install Go, Node.js LTS, and the WebView2 runtime manually, then re-run.'
    }
}

function Get-GoVersion {
    if (-not (Test-Command -Name 'go')) { return $null }
    $match = [regex]::Match((& go version), 'go([0-9]+\.[0-9]+(\.[0-9]+)?)')
    if ($match.Success) { return [version]$match.Groups[1].Value }
    return $null
}

function Install-Go {
    $current = Get-GoVersion
    if ($current -and $current -ge $RequiredGo) {
        Write-Step "Go $current is already installed"
        return
    }
    Write-Step "Installing Go $RequiredGo via winget"
    Assert-Winget
    winget install --id GoLang.Go -e --accept-source-agreements --accept-package-agreements
    if ($LASTEXITCODE -ne 0) { throw 'Go installation failed.' }
    Update-SessionPath
}

function Install-Node {
    if (Test-Command -Name 'npm') {
        Write-Step 'Node.js and npm are already installed'
        return
    }
    Write-Step 'Installing Node.js LTS via winget'
    Assert-Winget
    winget install --id OpenJS.NodeJS.LTS -e --accept-source-agreements --accept-package-agreements
    if ($LASTEXITCODE -ne 0) { throw 'Node.js installation failed.' }
    Update-SessionPath
}

function Install-WebView2 {
    $machineKey = 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
    $userKey = 'HKCU:\SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
    if ((Test-Path $machineKey) -or (Test-Path $userKey)) {
        Write-Step 'WebView2 runtime is already installed'
        return
    }
    Write-Step 'Installing the WebView2 runtime via winget'
    Assert-Winget
    winget install --id Microsoft.EdgeWebView2Runtime -e --accept-source-agreements --accept-package-agreements
    if ($LASTEXITCODE -ne 0) { throw 'WebView2 runtime installation failed.' }
}

Install-Go
Install-Node
Install-WebView2

Set-Location $RepoRoot

# Pure-Go SQLite fallback: no C toolchain needed for a Windows dev build.
$env:CGO_ENABLED = '0'

Write-Step 'Preparing embedded frontend assets'
$distDir = Join-Path $RepoRoot 'frontend\dist'
New-Item -ItemType Directory -Force -Path $distDir | Out-Null
$stub = Join-Path $distDir 'index.html'
if (-not (Test-Path $stub)) { New-Item -ItemType File -Path $stub | Out-Null }

# Wails decides whether to run npm ci from frontend/package.json.md5 and the
# bare existence of node_modules, so an interrupted install leaves an empty
# directory that it happily reports as "Installing frontend dependencies: Done".
# npm only writes .package-lock.json after a completed install, so treat that as
# the real marker instead of trusting the directory.
$npmMarker = Join-Path $RepoRoot 'frontend\node_modules\.package-lock.json'
if (-not (Test-Path $npmMarker)) {
    Write-Step 'Installing frontend dependencies'
    Push-Location (Join-Path $RepoRoot 'frontend')
    try {
        & npm ci
        if ($LASTEXITCODE -ne 0) { throw 'npm ci failed.' }
    } finally {
        Pop-Location
    }
}

Write-Step 'Downloading Go modules'
& go mod download
if ($LASTEXITCODE -ne 0) { throw 'go mod download failed.' }

Write-Step 'Building Logbook'
$buildArgs = @('tool', 'wails', 'build', '-skipbindings', '-nosyncgomod')
if ($Clean) { $buildArgs += '-clean' }
& go @buildArgs
if ($LASTEXITCODE -ne 0) { throw 'wails build failed.' }

$binary = Join-Path $RepoRoot 'build\bin\logbook.exe'
if ($NoRun) {
    Write-Step "Build complete: $binary"
    return
}

Write-Step "Launching $binary"
& $binary
