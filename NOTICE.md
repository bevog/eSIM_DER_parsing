# NOTICE — Copyright and sources

## This project (`eSIM_DER_parsing`)

Standalone eUICC/eSIM **DER/PEM profile package** parser and converter (UI + CLI).

- Converter application (`app/`, build scripts, UI): © repository contributors  
- Root license: see `LICENSE` (Apache-2.0 recommended for project packaging)

## third_party/sim_reader

| | |
|--|--|
| **Upstream** | https://github.com/1ph/sim_reader |
| **Copyright** | Copyright (c) 2025 Stanislav Poroshin |
| **License** | MIT — `third_party/sim_reader/LICENSE` |
| **Local additions** | `esim/json_export.go`, `esim/tlv_dump.go`, `algorithms/tuak_stub.go` |

## Sample profiles

GSMA **TS.48** Generic eUICC Test Profile samples (if included under `samples/` or `TS48 V7.0 eSIM_GTP_SAIP2.3/`) are provided under the terms of the GSMA public materials / Apache-2.0 tree, with the GSMA “as is” disclaimer.

## Specifications (reference only)

- TCA / SIMalliance eUICC Profile Package (SAIP) — DER Profile Elements  
- GSMA TS.48 — Generic eUICC Test Profile for Device Testing  
