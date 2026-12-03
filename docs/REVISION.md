# Revision & release process

This document is for maintainers who update the **converter tooling** or reorganize this repo for GitHub.

## Roles of version numbers

| File / place | What it means |
|--------------|----------------|
| `VERSION` | Converter / tooling release (e.g. `2.3.0`) |
| `CHANGELOG.md` | Human-readable history of tooling + docs |
| `app/main.go` → `appVersion` | Embedded in the binary UI / `/api/info` |
| GSMA TS.48 v7.0 / v7.1 | **Specification** versions (not the same as `VERSION`) |

Keep `VERSION` and `appVersion` identical when cutting a tool release.

## Directory ownership (what to edit where)

| Path | Edit when… |
|------|------------|
| `TS48 V7.0 eSIM_GTP_SAIP2.3/` | GSMA publishes a new package (prefer new folder + changelog note) |
| `third_party/sim_reader/esim/` | Profile decode/encode/export/JSON/TLV/Annex logic |
| `app/` | UI, CLI, PEM/DER input, local HTTP server |
| `build.ps1` / `build.sh` | Build flags / output paths |
| `NOTICE.md` | New third-party code or license change |
| `README.md` | User-facing overview / structure |
| `CHANGELOG.md` | Every user-visible change |

Legacy copies under `tools/` are historical; ship from `app/` + root build scripts.

## Release checklist

- [ ] Code + tests (`cd app && CGO_ENABLED=0 go test ./...`)
- [ ] Update `CHANGELOG.md` (`[Unreleased]` → dated version)
- [ ] Bump `VERSION` and `appVersion`
- [ ] Rebuild: `.\build.ps1` or `./build.sh` (and `TARGET=windows ./build.sh` if cutting a Windows EXE from Linux)
- [ ] CLI checks:
  ```text
  ./eSIM_Profile_Converter -cli -i samples/TS48_BERTLV_SUCI.der -o /tmp/out.txt -mode export -format text
  ./eSIM_Profile_Converter -cli -i samples/TS48_BERTLV_SUCI.der -o /tmp/out.json -mode export -format json
  ./eSIM_Profile_Converter -cli -i samples/TS48_BERTLV_SUCI.der -o /tmp/out.tlv -mode export -format tlv
  ./eSIM_Profile_Converter -cli -i samples/TS48_BERTLV_SUCI.der -o /tmp/out.annex.txt -mode export -format annex
  ```
- [ ] Confirm export text matches official `.txt` when applicable
- [ ] Commit; tag optional: `git tag -a tool-v2.3.0 -m "Converter 2.3.0"`
- [ ] Push to GitHub

## Pulling upstream GSMA updates

```text
git remote add gsma https://github.com/GSMATerminals/Generic-eUICC-Test-Profile-for-Device-Testing-Public.git
git fetch gsma
git merge gsma/master   # or rebase; resolve conflicts carefully
```

Do **not** overwrite `app/` or local `esim/` patches without review.

## Pulling upstream sim_reader updates

```text
# Prefer subtree or manual sync of third_party/sim_reader from https://github.com/1ph/sim_reader
# Re-apply local patches: esim/json_export.go, esim/tlv_dump.go, esim/annex_c.go,
# algorithms/tuak_stub.go, card/reader_stub.go
```

Document patch re-application in `CHANGELOG.md`.

## Binary policy for GitHub

- **Option A (simple):** Commit root / `dist/` converter binary for convenience.
- **Option B (clean):** Ignore `dist/` in git; attach binaries on GitHub Releases; CI builds via `build.ps1` / `build.sh`.

Document the chosen policy in the release notes.
