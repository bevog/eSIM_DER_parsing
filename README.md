# eSIM DER Parsing

Standalone tool to **parse and convert eUICC / eSIM profile packages** (TCA SAIP / GSMA TS.48 style).

| | |
|--|--|
| **Version** | See [`VERSION`](VERSION) |
| **Binary** | `eSIM_Profile_Converter.exe` (double-click or `Launch.bat`) |
| **No Python** | Engine linked in-process (Go) |

## Quick start

1. Double-click **`eSIM_Profile_Converter.exe`** or **`Launch.bat`**
2. Choose mode and output format
3. Select a `.der` / `.pem` / `.rename2der` file
4. Convert

### CLI

```powershell
.\eSIM_Profile_Converter.exe -cli -i samples\TS48_BERTLV_SUCI.der -o out.txt -mode export -format text
.\eSIM_Profile_Converter.exe -cli -i samples\TS48_BERTLV_SUCI.der -o out.json -mode export -format json
.\eSIM_Profile_Converter.exe -cli -i samples\TS48_BERTLV_SUCI.der -o out.tlv -mode export -format tlv
.\eSIM_Profile_Converter.exe -cli -i samples\TS48_BERTLV_SUCI.der -o out.annex.txt -mode export -format annex
```

### Output formats

| Format | Use |
|--------|-----|
| **Text** | Full ASN.1 Value Notation → file ends with **`.txt`** |
| **JSON** | Full structured dump → file ends with **`.json`** |
| **TLV** | Hierarchical BER-TLV hex dump (FAE) → file ends with **`.tlv`** |
| **Annex** | **Annex C side-by-side** (ASN.1 Format \| DER TLV encoding) → **`.annex.txt`** + dual panes in UI |
| **DER** | Compile Value Notation → binary **`.der`** |

The **Annex** format follows TCA *Profile Interoperability Technical Specification* Annex C: each Profile Element is shown with Value Notation on the left and hierarchical DER TLV hex on the right.

The tool **always applies the matching extension** (even if you type `out.txt` while JSON is selected, the file is written as `out.json`).

### Input formats

- **DER** — `.der`, `.rename2der`, `.bin`
- **PEM** — `.pem` or base64-wrapped DER
- **ASN.1 text** — Value Notation for compile

## Project structure

```text
eSIM_DER_parsing/
├── eSIM_Profile_Converter.exe   ← run this (after build)
├── Launch.bat
├── build.ps1 / build.sh         ← rebuild binary (Windows / Unix)
├── README.md
├── NOTICE.md                    ← copyright / third-party sources
├── LICENSE
├── VERSION
├── CHANGELOG.md
├── .gitignore
│
├── app/                         ← ★ Converter UI + CLI (Go)
│   ├── main.go
│   ├── engine.go                ← DER/PEM load, convert, TLV path
│   ├── engine_test.go           ← CLI/engine smoke tests
│   ├── go.mod                   ← replace → third_party/sim_reader
│   └── web/                     ← browser UI (embedded)
│
├── third_party/
│   └── sim_reader/              ← SAIP profile engine (MIT, with local TLV export)
│       └── esim/
│           ├── decoder.go / encoder.go / generator.go / parser.go
│           ├── json_export.go
│           ├── tlv_dump.go      ← hierarchical TLV hex dump
│           ├── annex_c.go       ← Annex C ASN.1 | DER TLV side-by-side
│           └── asn1/            ← BER TLV parser
│
└── samples/
    ├── TS48_BERTLV_SUCI.der
    └── TS48_BERTLV_SUCI_tlv_reference.txt
```

Optional GSMA materials may also live in this folder if you copied the full TS.48 tree (`TS48 V7.0 eSIM_GTP_SAIP2.3/`, docs). They are **samples / reference**, not required to run the converter.

## Build from source

Requirements: [Go](https://go.dev/dl/) 1.21+

**Windows**

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

**Linux / macOS**

```bash
chmod +x build.sh
./build.sh
# Cross-build Windows EXE:
TARGET=windows ./build.sh
```

Produces:

- `dist/eSIM_Profile_Converter` (or `.exe`)
- same name at repo root for convenience

`CGO_ENABLED=0` is the default: profile convert/export works without `libpcsclite`. Live PC/SC card I/O still needs CGO + PC/SC on non-Windows hosts.

## Copyright and sources

See **[NOTICE.md](NOTICE.md)**.

| Component | Source | License |
|-----------|--------|---------|
| Converter app (`app/`) | This project | Apache-2.0 (see `LICENSE`) unless stated otherwise |
| Profile engine | [1ph/sim_reader](https://github.com/1ph/sim_reader) © Stanislav Poroshin (+ local patches) | MIT — `third_party/sim_reader/LICENSE` |
| Sample TS.48 profiles | GSMA public TS.48 materials | Apache-2.0 + GSMA disclaimer |

## Revisions

1. Edit `app/` and/or `third_party/sim_reader/esim/`
2. Bump `VERSION` and `app/main.go` → `appVersion`
3. Update `CHANGELOG.md`
4. Run `build.ps1`
5. Smoke-test CLI on `samples\`

## Related

Upstream GSMA profiles:  
https://github.com/GSMATerminals/Generic-eUICC-Test-Profile-for-Device-Testing-Public
