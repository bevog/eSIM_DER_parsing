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
