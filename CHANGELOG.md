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

## [2.2.1] — 2026-07-16

### Changed

- **Annex C line correlation**: ASN.1 Format and DER TLV rows are generated together from the PE TLV tree (1:1 field ↔ encoding), not zip-by-line-index
  - Closing braces no longer steal the next field’s TLV line
  - Dual panes share equal line counts; UI line numbers + sync scroll for side-by-side compare
  - Field labels for header, MF, PIN/PUK, AKA, SD, RFM, GFM, and common FCP tags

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

1. Edit code under `tools/profile_converter_gui/app/` and/or `tools/sim_reader/esim/`.  
2. Bump `VERSION` and `app/main.go` `appVersion` (keep them in sync).  
3. Add a dated section under `[Unreleased]` then rename to `[x.y.z] — YYYY-MM-DD`.  
4. Rebuild: `tools/profile_converter_gui/build_exe.ps1`.  
5. Smoke-test CLI convert on `TS48 V7.0 eSIM_GTP_SAIP2.3/*`.  
6. Commit with message referencing the changelog version.
