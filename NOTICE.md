# NOTICE — Copyright and Third-Party Sources

This repository combines **GSMA TS.48 Generic eUICC Test Profile** materials with optional open-source tooling for parsing and converting eUICC profile packages (DER / PEM / ASN.1 text).

## 1. GSMA TS.48 profile materials (this repository root)

| Item | Detail |
|------|--------|
| **Project** | Generic eUICC Test Profile for Device Testing (public) |
| **Upstream** | [GSMATerminals/Generic-eUICC-Test-Profile-for-Device-Testing-Public](https://github.com/GSMATerminals/Generic-eUICC-Test-Profile-for-Device-Testing-Public) |
| **Specification** | GSMA **TS.48** *Generic eUICC Test Profile for Device Testing* (use **v7.0** profile package / structure; **v7.1** is editorial to the test specification Annex F) |
| **License file** | Root [`LICENSE`](LICENSE) — **Apache License 2.0** (as published with the public GSMA repo) |
| **GSMA disclaimer** | Documents and files are provided by the GSMA for information and third-party internal use only. The GSMA cannot be held accountable for the use of the document or file. Provided “as is” without any warranty or liability attached. |

Typical GSMA-origin assets in this tree:

- `TS.48 v7.1 Generic eUICC Test Profile for DevicTesting.docx`
- `TS.48 v7.0 eSIM_GTP_Profile_Structure.xlsx`
- `TS48 V7.0 eSIM_GTP_SAIP2.3/` (and zip) — reference ASN.1 text + DER-class profile packages (SAIP 2.3)

Profile packages follow **TCA / SIMalliance eUICC Profile Package (SAIP)** interoperable format (DER-encoded Profile Elements).

---

## 2. eSIM Profile Converter (integrated tool)

| Item | Detail |
|------|--------|
| **Location** | `tools/profile_converter_gui/` |
| **Purpose** | Standalone converter UI + CLI: DER/PEM ↔ ASN.1 text / full JSON |
| **Original work** | Local integration, web UI, PEM input, full JSON export helper — **Copyright (c) 2026** repository maintainers / contributors |
| **Engine dependency** | Links in-process against `tools/sim_reader/esim` (not a separate runtime binary) |
| **Suggested license for *new* converter sources** | Same as root (**Apache-2.0**), or state explicitly in `tools/profile_converter_gui/LICENSE` if different |

When redistributing the built `eSIM_Profile_Converter.exe`, retain this NOTICE and the licenses of linked components (especially **sim_reader** MIT).

---

## 3. sim_reader (upstream)

| Item | Detail |
|------|--------|
| **Location** | `tools/sim_reader/` |
| **Upstream** | [1ph/sim_reader](https://github.com/1ph/sim_reader) |
| **Copyright** | Copyright (c) 2025 **Stanislav Poroshin** |
| **License** | **MIT** — see `tools/sim_reader/LICENSE` |
| **Local modifications** | e.g. `esim/json_export.go` (full JSON export), `algorithms/tuak_stub.go` (CGO-free build stub). Preserve MIT notice when redistributing. |

---

## 4. asn1Play (optional upstream tool)

| Item | Detail |
|------|--------|
| **Location** | `tools/asn1Play/` |
| **Upstream** | [impratikjaiswal/asn1Play](https://github.com/impratikjaiswal/asn1Play) |
| **License** | **GNU GPL v3.0** — see `tools/asn1Play/LICENSE` |
| **Author** | Pratik Jaiswal et al. |
| **Note** | Optional ASN.1 playground (SGP.22 / SGP.32 / SAIP schemas). **Not** required to run `eSIM_Profile_Converter.exe`. If you redistribute modifications of asn1Play, GPL-3.0 obligations apply to that component. |

---

## 5. Specifications (normative references — not redistributed as code)

| Spec | Role |
|------|------|
| GSMA TS.48 | Generic eUICC test profile content |
| TCA / SIMalliance eUICC Profile Package (SAIP) | DER PE format / PEDefinitions |
| GSMA SGP.22 / SGP.32 | RSP / IoT RSP (related; used by asn1Play samples) |
| 3GPP TS 31.102 / 31.103 | USIM / ISIM file systems (profile content) |

---

## 6. How to attribute in your fork or product

1. Keep root `LICENSE` (Apache-2.0) for GSMA-published tree material unless your legal counsel advises otherwise.  
2. Keep `tools/sim_reader/LICENSE` (MIT) and copyright line for Poroshin.  
3. Keep `tools/asn1Play/LICENSE` (GPL-3.0) if you ship that tree.  
4. Ship this `NOTICE.md` (or equivalent) with binaries.  
5. Update **CHANGELOG.md** and **VERSION** when you release tooling changes (see root README § Revision process).
