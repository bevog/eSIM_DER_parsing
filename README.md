# Generic eUICC Test Profile for Device Testing

[![TS.48](https://img.shields.io/badge/GSMA-TS.48%20v7.0%2Fv7.1-blue)](https://github.com/GSMATerminals/Generic-eUICC-Test-Profile-for-Device-Testing-Public)
[![Tool](https://img.shields.io/badge/converter-v2.0.0-green)](CHANGELOG.md)
[![License](https://img.shields.io/badge/root%20license-Apache--2.0-orange)](LICENSE)

GSMA **TS.48** defines a **Generic eUICC Test Profile** for system-simulator-based device testing (GCF / PTCRB and related), especially for devices with **non-removable (embedded) UICC / eSIM**.

This repository contains:

1. **Official TS.48 profile materials** (GSMA public content)  
2. **Optional open-source tools** to parse and convert profile packages (**DER / PEM ↔ human-readable text / full JSON**)

> **Current profile package:** use **TS.48 v7.0** (`eSIM_GTP_SAIP2.3`).  
> **TS.48 v7.1** is an editorial change to Annex F of the test specification.  
> TS.48 v1–v6 are deprecated.

---

## Table of contents

- [Quick start (converter)](#quick-start-converter)
- [Repository structure](#repository-structure)
- [TS.48 profile packages](#ts48-profile-packages)
- [Tools](#tools)
- [Copyright, sources, and licenses](#copyright-sources-and-licenses)
- [Revision and maintenance](#revision-and-maintenance)
- [GSMA release notes (historical)](#gsma-release-notes-historical)
- [Disclaimer](#disclaimer)

---

## Quick start (converter)

**No Python required.** Double-click:

```text
tools/profile_converter_gui/dist/eSIM_Profile_Converter.exe
```

or:

```text
tools/profile_converter_gui/Launch Profile Converter.bat
```

| Input | Output |
|-------|--------|
| `.der` / `.rename2der` / `.bin` (DER) | ASN.1 Value Notation `.txt` |
| `.pem` (PEM or base64 body) | Full structured `.json` |
| `.txt` / `.asn1` (Value Notation) | Binary `.der` |

CLI example:

```text
tools\profile_converter_gui\dist\eSIM_Profile_Converter.exe -cli ^
  -i "TS48 V7.0 eSIM_GTP_SAIP2.3\TS48 V7.0 eSIM_GTP_SAIP2.3_BERTLV_SUCI.rename2der" ^
  -o out.json -mode export -format json
```

Rebuild after source changes:

```powershell
cd tools\profile_converter_gui
.\build_exe.ps1
```

Requires [Go](https://go.dev/dl/) 1.21+. Details: [`tools/profile_converter_gui/README.md`](tools/profile_converter_gui/README.md).

---

## Repository structure

```text
Generic-eUICC-Test-Profile-for-Device-Testing-Public/
│
├── README.md                          ← This file (overview + structure)
├── LICENSE                            ← Apache-2.0 (root / GSMA public tree)
├── NOTICE.md                          ← Copyright & third-party attribution (read before redistribute)
├── CHANGELOG.md                       ← Tooling release history
├── VERSION                            ← Converter tool version (e.g. 2.0.0)
├── .gitignore
│
├── docs/
│   └── REVISION.md                    ← How to cut releases & sync upstream
│
├── TS.48 v7.1 Generic eUICC Test Profile for DevicTesting.docx
├── TS.48 v7.0 eSIM_GTP_Profile_Structure.xlsx
├── TS48 V7.0 eSIM_GTP_SAIP2.3.zip
├── TS48 V7.0 eSIM_GTP_SAIP2.3/        ← Reference profile packages (v7.0 / SAIP 2.3)
│   ├── *_BERTLV_SUCI.rename2der|.der|.txt
│   ├── *_BERTLV_SUCI_NoRAMRFM.*
│   ├── *_NoBERTLV.*
│   └── *_NoBERTLV_NoRAMRFM.*
│
└── tools/                             ← Conversion & analysis utilities
    ├── README.md
    ├── profile_converter_gui/         ← ★ Primary integrated converter (ship this)
    │   ├── README.md
    │   ├── build_exe.ps1
    │   ├── Launch Profile Converter.bat
    │   ├── app/                       ← Go sources (UI + engine glue)
    │   │   ├── main.go
    │   │   ├── engine.go              ← DER/PEM load, convert, CLI/API
    │   │   ├── go.mod                 ← replaces → ../../sim_reader
    │   │   └── web/                   ← Embedded browser UI
    │   │       ├── index.html
    │   │       ├── app.js
    │   │       └── style.css
    │   └── dist/
    │       └── eSIM_Profile_Converter.exe
    │
    ├── sim_reader/                    ← Upstream MIT library + local patches
    │   ├── LICENSE                    ← MIT © Stanislav Poroshin
    │   ├── README.md
    │   ├── esim/                      ← SAIP profile package codec
    │   │   ├── decoder.go / encoder.go / parser.go / generator.go
    │   │   ├── json_export.go         ← Local: full JSON export
    │   │   └── ...
    │   ├── algorithms/tuak_stub.go    ← Local: CGO-free Windows build
    │   └── ...
    │
    └── asn1Play/                      ← Optional GPL-3.0 ASN.1 playground
        ├── LICENSE
        └── README.md
```

### What is “source of truth” for conversion?

| Concern | Path |
|---------|------|
| Decode / encode / Value Notation | `tools/sim_reader/esim/` |
| Full JSON document shape | `tools/sim_reader/esim/json_export.go` |
| File picker, PEM, CLI, packaging | `tools/profile_converter_gui/app/` |
| Official reference profiles | `TS48 V7.0 eSIM_GTP_SAIP2.3/` |

---

## TS.48 profile packages

Unpacked package folder: **`TS48 V7.0 eSIM_GTP_SAIP2.3/`**

| Variant (typical) | Description |
|-------------------|-------------|
| BERTLV + SUCI | SAIP 2.3 with BER-TLV / SUCI-related content |
| BERTLV + SUCI, No RAM/RFM | Without RAM/RFM elements |
| No BERTLV | Without BER-TLV |
| No BERTLV, No RAM/RFM | Minimal of the two options above |

Each variant is commonly provided as:

- **`.rename2der` / `.der`** — binary profile package (DER)  
- **`.txt`** — ASN.1 Value Notation (human-readable)

Rename `.rename2der` → `.der` only if a tool requires the extension; content is already DER.

Structure spreadsheet: `TS.48 v7.0 eSIM_GTP_Profile_Structure.xlsx`.

---

## Tools

| Tool | License | Role | Required for converter EXE? |
|------|---------|------|------------------------------|
| **profile_converter_gui** | Apache-2.0 (recommended for new code) | Integrated UI/CLI converter | Yes (this is the product) |
| **sim_reader** (`esim` pkg) | MIT | Profile package engine (linked in-process) | Yes (as library) |
| **asn1Play** | GPL-3.0 | Optional SGP.22 / SAIP ASN.1 playground | No |

See [`tools/README.md`](tools/README.md).

---

## Copyright, sources, and licenses

**Full attribution:** [`NOTICE.md`](NOTICE.md)

| Component | Copyright / source | License |
|-----------|-------------------|---------|
| GSMA TS.48 materials (docs, xlsx, reference profiles) | GSMA / GSMATerminals public project | Root **Apache-2.0** (`LICENSE`) + GSMA disclaimer |
| Upstream repo | https://github.com/GSMATerminals/Generic-eUICC-Test-Profile-for-Device-Testing-Public | Apache-2.0 |
| sim_reader | © 2025 Stanislav Poroshin — https://github.com/1ph/sim_reader | **MIT** |
| Local patches to sim_reader (`json_export.go`, `tuak_stub.go`) | Repository contributors | MIT (same as host package) |
| eSIM Profile Converter app | © 2026 repository contributors | Apache-2.0 (root) unless otherwise stated |
| asn1Play | Pratik Jaiswal et al. — https://github.com/impratikjaiswal/asn1Play | **GPL-3.0** |

### Specifications (not code)

- GSMA **TS.48** Generic eUICC Test Profile for Device Testing  
- TCA / SIMalliance **eUICC Profile Package (SAIP)** interoperable format  
- Related: GSMA SGP.22 / SGP.32; 3GPP TS 31.102 / 31.103 (file content)

When you **publish this fork on GitHub**, keep `LICENSE`, `NOTICE.md`, and third-party `LICENSE` files under `tools/`.

---

## Revision and maintenance

| Document | Purpose |
|----------|---------|
| [`VERSION`](VERSION) | Current converter version |
| [`CHANGELOG.md`](CHANGELOG.md) | What changed in each tool release |
| [`docs/REVISION.md`](docs/REVISION.md) | Step-by-step release & upstream-sync process |

**Minimal future update flow:**

1. Change code under `tools/…`  
2. Update `CHANGELOG.md` + bump `VERSION` (+ `appVersion` in `main.go`)  
3. Run `tools/profile_converter_gui/build_exe.ps1`  
4. Smoke-test against `TS48 V7.0 eSIM_GTP_SAIP2.3/*`  
5. Commit & push / tag `tool-vX.Y.Z`

---

## GSMA release notes (historical)

The following notes are retained from the original GSMA public README.

### Deprecated versions

- **TS.48 eSIM GTP v1.0–v6** — deprecated.  
- **Please ONLY use TS.48 v7.0** for the profile package / structure.  
- **TS.48 v7.1** — editorial change to Annex F of the test specification.

### Background (v1.x)

Both ASN.1 profiles were compliant with SIMalliance Interoperable Profile v2.1 and implemented the content of the TS.48 Excel structure. Two ASN.1 variants existed due to different interpretations of PIN PE handling (v1A vs v1B DF Telecom selection). Later SIMalliance / TCA versions resolved such interpretation differences.

### Background (v2.x+)

TS.48 V2.0 added content for 5G SA and V2X test cases for SIM Alliance 2.1 and 2.3. V3.0 addressed 3GPP TS 31.102 Rel-15 compatibility (e.g. EF-NSI notes). Subsequent versions refined the package through **v7.0**.

---

## Disclaimer

This document and files are provided by the **GSMA** for information and third-party internal use only.  
The GSMA cannot be held accountable for the use of the document or file.  
It is provided **“as is”** without any warranty or liability attached.

Tooling in `tools/` is provided by its respective authors under the licenses listed in [`NOTICE.md`](NOTICE.md), also **without warranty**.

---

## Links

- GSMA resources: [TS.48 Generic eUICC Test Profile](https://www.gsma.com/get-involved/working-groups/gsma_resources/ts-48-generic-euicc-test-profile-for-device-testing/)  
- Upstream GitHub: [GSMATerminals/Generic-eUICC-Test-Profile-for-Device-Testing-Public](https://github.com/GSMATerminals/Generic-eUICC-Test-Profile-for-Device-Testing-Public)
