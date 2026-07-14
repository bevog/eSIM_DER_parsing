# eSIM Profile Converter

Standalone Windows tool to convert **TCA SAIP / GSMA TS.48** eUICC profile packages.

**Tool version:** see repository root [`VERSION`](../../VERSION) (currently **2.0.0**).

## Features

- **Integrated engine** — links `sim_reader/esim` in-process (no Python, no external `sim_reader.exe`)
- **Input:** DER (`.der`, `.rename2der`, `.bin`), **PEM** (`.pem` / base64), ASN.1 Value Notation text
- **Output:** full ASN.1 **text**, full structured **JSON**, binary **DER**
- Browser UI (responsive) + CLI

## Copyright and source

| Piece | Source | License |
|-------|--------|---------|
| This app (`app/*`, `build_exe.ps1`, UI) | Repository contributors © 2026 | Apache-2.0 (repo root) |
| Profile codec | [1ph/sim_reader](https://github.com/1ph/sim_reader) © 2025 Stanislav Poroshin | MIT — `../sim_reader/LICENSE` |
| Reference profiles | GSMA TS.48 public materials | Apache-2.0 — repo root `LICENSE` + GSMA disclaimer |

Full attribution: [`../../NOTICE.md`](../../NOTICE.md).

## Run

```text
dist\eSIM_Profile_Converter.exe
```

or `Launch Profile Converter.bat`.

### CLI

```text
eSIM_Profile_Converter.exe -cli -i profile.der -o out.txt  -mode export -format text
eSIM_Profile_Converter.exe -cli -i profile.pem -o out.json -mode export -format json
eSIM_Profile_Converter.exe -cli -i profile.txt -o out.der  -mode compile
```

## Project layout (this folder)

```text
profile_converter_gui/
├── README.md                 ← This file
├── build_exe.ps1             ← Build integrated EXE (Go)
├── Launch Profile Converter.bat
├── app/                      ← ★ Source of truth for the product
│   ├── main.go               ← HTTP UI server + CLI flags; appVersion
│   ├── engine.go             ← Load DER/PEM/text; convert; paths
│   ├── go.mod / go.sum       ← module esm_profile_converter → sim_reader
│   └── web/                  ← Embedded static UI
│       ├── index.html
│       ├── app.js
│       └── style.css
└── dist/
    └── eSIM_Profile_Converter.exe
```

Legacy: `profile_converter_gui.py` (Python/tk) is obsolete; do not ship.

## Rebuild

```powershell
# From repo root or this folder
.\build_exe.ps1
```

Requirements: Go 1.21+, `tools/sim_reader` present (used via `replace` in `go.mod`).

## Input formats

| Format | Extensions |
|--------|------------|
| DER | `.der`, `.rename2der`, `.bin` |
| PEM | `.pem`, `-----BEGIN…-----`, pure base64 |
| ASN.1 text | `.txt`, `.asn1`, `.asn` |

## Output formats

| Format | Content |
|--------|---------|
| Text | Full ASN.1 Value Notation (`esim export`) or decode summary |
| JSON | `summary` + all PE `elements` + `asn1ValueNotation` (full) |

## Future revisions

1. Edit `app/engine.go` / `app/web/*` / `../sim_reader/esim/*`  
2. Bump root `VERSION` and `app/main.go` → `appVersion`  
3. Update root `CHANGELOG.md`  
4. Run `build_exe.ps1`  
5. Smoke-test CLI on `TS48 V7.0 eSIM_GTP_SAIP2.3/`  

See [`../../docs/REVISION.md`](../../docs/REVISION.md).
