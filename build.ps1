# Build eSIM DER parsing standalone EXE (integrated engine, no Python)
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
$App = Join-Path $Root "app"
$Dist = Join-Path $Root "dist"
$Name = "eSIM_Profile_Converter.exe"

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error "Go toolchain not found. Install from https://go.dev/dl/"
}

New-Item -ItemType Directory -Force -Path $Dist | Out-Null
Push-Location $App
try {
    $env:CGO_ENABLED = "0"
    Write-Host "Building eSIM DER parser (CGO_ENABLED=0)..."
    go mod tidy
    if ($LASTEXITCODE -ne 0) { throw "go mod tidy failed" }
    go build -ldflags="-s -w" -o (Join-Path $Dist $Name) .
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }

    $Exe = Join-Path $Dist $Name
    # Root copy for double-click convenience
    Copy-Item $Exe (Join-Path $Root $Name) -Force
    $Portable = Join-Path $Dist "portable"
    New-Item -ItemType Directory -Force -Path $Portable | Out-Null
    Copy-Item $Exe (Join-Path $Portable $Name) -Force

    $ver = "unknown"
    if (Test-Path (Join-Path $Root "VERSION")) {
        $ver = (Get-Content (Join-Path $Root "VERSION") -Raw).Trim()
    }

    @"
eSIM DER Parsing Tool v$ver
===========================

Double-click: eSIM_Profile_Converter.exe

No Python. SAIP/eUICC profile engine is linked inside this program.
Opens a local browser UI for conversion.

Input:  DER, PEM, .rename2der, ASN.1 Value Notation text
Output: Text (Value Notation), full JSON, TLV hex dump (FAE), Annex C, DER

CLI:
  eSIM_Profile_Converter.exe -cli -i profile.der -o out.txt -mode export -format text
  eSIM_Profile_Converter.exe -cli -i profile.der -o out.json -mode export -format json
  eSIM_Profile_Converter.exe -cli -i profile.der -o out.tlv -mode export -format tlv
  eSIM_Profile_Converter.exe -cli -i profile.der -o out.annex.txt -mode export -format annex
  eSIM_Profile_Converter.exe -cli -i profile.txt -o out.der -mode compile

Samples: samples\

Linux/macOS: ./build.sh   (or TARGET=windows ./build.sh for cross-EXE)
"@ | Set-Content (Join-Path $Portable "README.txt") -Encoding UTF8

    Write-Host ""
    Write-Host "SUCCESS"
    Write-Host "  $Exe"
    Write-Host "  $(Join-Path $Root $Name)"
    Get-Item $Exe | Format-List FullName, Length, LastWriteTime
}
finally {
    Pop-Location
}
