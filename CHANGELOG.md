# Changelog

All notable changes to **tooling and documentation** in this repository are recorded here.  
GSMA TS.48 profile package versioning follows GSMA releases (currently **v7.0** packages / structure; **v7.1** editorial doc).

Format inspired by [Keep a Changelog](https://keepachangelog.com/).  
Versioning for the converter tool: `MAJOR.MINOR.PATCH` (see `VERSION`).

---

## [Unreleased]

### Planned / ideas

- (add items here before cutting a release)

---

## [2.3.0] — 2026-12-03

### Added

- **Drag-and-drop** input on the converter UI (drop zone + whole-window drop)
- Status pill (ready / busy / ok / error) and live footer version from `/api/info`
- Copy actions for log + Annex C ASN.1 / TLV panes
- Keyboard shortcut: **Ctrl/⌘+Enter** to convert
- Wire **startup drag-drop argv** (`startupInput`) into the UI path field
- `build.sh` for native Linux/macOS builds and `TARGET=windows` cross-EXE
- App package tests: extension helpers, TLV/Annex export, text↔DER round-trip on sample

### Fixed

- Linux / `CGO_ENABLED=0` builds no longer fail linking `libpcsclite`: PC/SC `card.Reader` uses a stub when CGO is off (Windows still uses real PC/SC)
- Maintainer docs still pointed at pre-standalone `tools/profile_converter_gui` paths — updated to `app/` + `third_party/sim_reader`

---

## [2.2.2] — 2026-07-16

### Fixed

- Annex C **left panel** restored to standard ASN.1 Value Notation (`GenerateValueNotation`), same as text export — no longer rewritten by TLV-driven labels

---

## [2.2.1] — 2026-07-16

### Changed

- Annex C dual view: dual panes + optional line numbers / sync scroll
- (superseded for left column by 2.2.2 — left is Value Notation again)

---

## [2.2.0] — 2026-07-16

### Added

- **Annex C side-by-side view** (`-format annex`)
  - Left: ASN.1 Value Notation; right: hierarchical DER TLV encoding (per Profile Element)
  - Layout aligned with TCA *Profile Interoperability Technical Specification* Annex C
  - Export file: monospaced dual columns → **`.annex.txt`**
  - UI: dual scrollable panes with optional sync-scroll after convert
  - Engine: `esim.BuildAnnexCDocument` / `FormatAnnexCSideBySide` (2-space TLV indent for Annex C)

### Fixed

- Exhaustive TLV expansion: short constructed tags (e.g. `a5 10`) no longer compacted onto one line
- `FormatTLVHexDumpIndent` for configurable nest indent (4-space FAE default; 2-space Annex C)

---

## [2.1.0] — 2026-07-14 / 2026-07-15

### Added

- **Standalone project** `F:\git_projects\eSIM_DER_parsing` (converter + engine + samples + EXE at repo root)
- **TLV hex-dump export** (`-format tlv`) for FAE structure review
  - Hierarchical BER-TLV dump (indent + tag + length + continuous value hex)
  - Style aligned with TS.48 SAIP reference dumps (`a0 819f` / nested `80 01 02` …)
  - Available in standalone EXE UI + CLI; dumps raw DER after PEM unwrap
  - Default output name: `{base}_tlv.txt`

### Fixed

- `esim` tests: embed pattern for `testdata/variant3/*` so package tests build without missing `*.json`

---

## [2.0.0] — 2026-07-14

### Added

- Integrated **eSIM Profile Converter** (`tools/profile_converter_gui/app/`)
  - In-process SAIP engine (links `sim_reader/esim`; no Python runtime; no external `sim_reader.exe`)
  - Browser UI (responsive) + CLI (`-cli`)
  - Input: **DER**, **PEM** (standard / base64), `.rename2der`, ASN.1 Value Notation text
  - Output: ASN.1 **text**, full structured **JSON** (summary + all PEs + embedded ASN.1 text), DER compile
- `tools/sim_reader/esim/json_export.go` — full profile JSON export
- `tools/sim_reader/algorithms/tuak_stub.go` — CGO-free stub for Windows builds without gcc
- Project docs: `NOTICE.md`, `CHANGELOG.md`, `VERSION`, root README structure & revision guide

### Verified

- TS.48 v7.0 SAIP2.3 BERTLV_SUCI: DER → text byte-identical to official `.txt`; text → DER round-trip; PEM parity

### Notes

- Optional vendor trees: `tools/sim_reader` (MIT), `tools/asn1Play` (GPL-3.0)
- Legacy Python GUI script retained only as historical; **ship Go binary** from `dist/`

---

## [1.0.0] — GSMA baseline

### GSMA content

- Public TS.48 Generic eUICC Test Profile materials (see upstream GSMATerminals repo)
- Profile package SAIP 2.3 (v7.0), structure spreadsheet, test profile document (v7.1 editorial)

---

## How to add a new revision

1. Edit code under `app/` and/or `third_party/sim_reader/esim/`.  
2. Bump `VERSION` and `app/main.go` `appVersion` (keep them in sync).  
3. Add a dated section under `[Unreleased]` then rename to `[x.y.z] — YYYY-MM-DD`.  
4. Rebuild: `.\build.ps1` (Windows) or `./build.sh` (Linux/macOS; `TARGET=windows ./build.sh` for EXE).  
5. Smoke-test CLI convert on `samples/` (and optional TS.48 tree).  
6. Commit with message referencing the changelog version.
