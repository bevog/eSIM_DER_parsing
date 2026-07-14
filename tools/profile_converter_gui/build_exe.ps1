# Build standalone integrated eSIM Profile Converter (Go, no Python, no external engine)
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
    Write-Host "Building integrated engine+UI (CGO_ENABLED=0)..."
    go mod tidy
    go build -ldflags="-s -w" -o (Join-Path $Dist $Name) .
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }

    $Exe = Join-Path $Dist $Name
    $Portable = Join-Path $Dist "portable"
    New-Item -ItemType Directory -Force -Path $Portable | Out-Null
    Copy-Item $Exe (Join-Path $Portable $Name) -Force

    @"
eSIM Profile Converter v2 — standalone
======================================

Double-click: eSIM_Profile_Converter.exe

- No Python required
- No separate sim_reader.exe — SAIP engine is linked inside this program
- Opens a local browser UI (responsive to your screen)

Modes:
  DER → Text (full ASN.1 Value Notation)
  DER → JSON (full PE dump + summary + embedded ASN.1 text)
  Text → DER
  Decode summary (text or full JSON)

CLI (optional):
  eSIM_Profile_Converter.exe -cli -i profile.der -o out.json -mode export -format json
"@ | Set-Content (Join-Path $Portable "README.txt") -Encoding UTF8

    Write-Host ""
    Write-Host "SUCCESS: $Exe"
    Get-Item $Exe | Format-List FullName, Length, LastWriteTime
}
finally {
    Pop-Location
}
