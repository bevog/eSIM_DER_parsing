# Tools

Utilities for working with GSMA TS.48 / TCA SAIP eUICC profile packages.

| Path | Description | Upstream / license |
|------|-------------|--------------------|
| [`profile_converter_gui/`](profile_converter_gui/) | **Primary product** — integrated DER/PEM converter (Go UI + CLI) | Local app; engine via sim_reader **MIT** |
| [`sim_reader/`](sim_reader/) | SAIP profile package library (decode/encode/export) | [1ph/sim_reader](https://github.com/1ph/sim_reader) **MIT** |
| [`asn1Play/`](asn1Play/) | Optional ASN.1 encode/decode playground (SGP.22 / SAIP) | [impratikjaiswal/asn1Play](https://github.com/impratikjaiswal/asn1Play) **GPL-3.0** |

## Recommended: Profile Converter

```text
profile_converter_gui/dist/eSIM_Profile_Converter.exe
```

- No Python, no separate backend EXE  
- Input: DER, PEM, ASN.1 text  
- Output: text, full JSON, DER  

Build: `profile_converter_gui/build_exe.ps1`  
Docs: `profile_converter_gui/README.md` · root [`NOTICE.md`](../NOTICE.md) · [`CHANGELOG.md`](../CHANGELOG.md)

## Local patches to sim_reader

When upgrading upstream `sim_reader`, re-apply or merge:

| File | Purpose |
|------|---------|
| `esim/json_export.go` | Full JSON export for converter |
| `algorithms/tuak_stub.go` | Build without CGO/gcc on Windows |

Record the upgrade in root `CHANGELOG.md`.
