# Revision & release process

This document is for maintainers who update the **converter tooling** or reorganize this repo for GitHub.

## Roles of version numbers

| File / place | What it means |
|--------------|----------------|
| `VERSION` | Converter / tooling release (e.g. `2.0.0`) |
| `CHANGELOG.md` | Human-readable history of tooling + docs |
| `tools/profile_converter_gui/app/main.go` → `appVersion` | Embedded in the binary UI |
| GSMA TS.48 v7.0 / v7.1 | **Specification** versions (not the same as `VERSION`) |

Keep `VERSION` and `appVersion` identical when cutting a tool release.

## Directory ownership (what to edit where)

| Path | Edit when… |
|------|------------|
| `TS48 V7.0 eSIM_GTP_SAIP2.3/` | GSMA publishes a new package (prefer new folder + changelog note) |
| `tools/sim_reader/esim/` | Profile decode/encode/export/JSON logic |
| `tools/profile_converter_gui/app/` | UI, CLI, PEM/DER input, packaging |
| `tools/profile_converter_gui/build_exe.ps1` | Build flags / output paths |
| `NOTICE.md` | New third-party code or license change |
| `README.md` | User-facing overview / structure |
| `CHANGELOG.md` | Every user-visible change |

## Release checklist

- [ ] Code + tests (manual CLI smoke test on all four TS.48 variants if possible)
- [ ] Update `CHANGELOG.md` (`[Unreleased]` → dated version)
- [ ] Bump `VERSION` and `appVersion`
- [ ] `cd tools/profile_converter_gui && .\build_exe.ps1`
- [ ] CLI checks:
  ```text
  dist\eSIM_Profile_Converter.exe -cli -i "..\..\TS48 V7.0 eSIM_GTP_SAIP2.3\....rename2der" -o out.txt -mode export -format text
  dist\eSIM_Profile_Converter.exe -cli -i same -o out.json -mode export -format json
  ```
- [ ] Confirm export text matches official `.txt` when applicable
- [ ] Commit; tag optional: `git tag -a tool-v2.0.0 -m "Converter 2.0.0"`
- [ ] Push to GitHub

## Pulling upstream GSMA updates

```text
git remote add gsma https://github.com/GSMATerminals/Generic-eUICC-Test-Profile-for-Device-Testing-Public.git
git fetch gsma
git merge gsma/master   # or rebase; resolve conflicts carefully under tools/
```

Do **not** overwrite `tools/profile_converter_gui` or local `esim/json_export.go` without review.

## Pulling upstream sim_reader updates

```text
# Prefer subtree or manual sync of tools/sim_reader from https://github.com/1ph/sim_reader
# Re-apply local patches: esim/json_export.go, algorithms/tuak_stub.go
```

Document patch re-application in `CHANGELOG.md`.

## Binary policy for GitHub

- **Option A (simple):** Commit `tools/profile_converter_gui/dist/eSIM_Profile_Converter.exe` for convenience.  
- **Option B (clean):** Ignore `dist/` in git; attach EXE on GitHub Releases; CI builds via `build_exe.ps1`.

Document the chosen policy in the release notes.
