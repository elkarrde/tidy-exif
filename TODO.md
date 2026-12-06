# tidy-exif — TODO

This file started as the implementation guide for the v0.1.0 build. Phases 1–8 are
implemented and the test suite passes; only the release tasks in Phase 9 remain.
Checkboxes below reflect actual code state as of 2026-06-19, with notes where the
implementation diverged from the original plan.

---

## Context

- Language: Go (`go.mod` declares **`go 1.16`** — note: not 1.21 as originally planned)
- Primary platform: Windows (`.exe`), cross-compiled from Linux/macOS if needed
- Related project in same repo: `../exif2xlsx/` — file-walking pattern reused from there
- Key constraint: XMP writes are done via raw byte manipulation of the JPEG APP1 segment
- **Divergence:** the planned `goexif` dependency was dropped — the read/check path is
  also hand-rolled (see `jpeg.go` / `xmp.go`), so the only third-party dep is
  `github.com/BurntSushi/toml`
- Flag style: support both `/flag` (Windows) and `--flag` (Unix) transparently

---

## Phase 1 — Scaffold

- [x] Create `go.mod` with module name `codeberg.org/elkarrde/tidy-exif` *(declares `go 1.16`)*
- [x] ~~Add dependency: `github.com/rwcarlsen/goexif`~~ — dropped; not used, parser is hand-rolled
- [x] Add dependency: `github.com/BurntSushi/toml` for config file parsing
- [x] Create `Makefile` with targets: `build`, `build-windows`, `clean`
- [x] Create `main.go` with version/build constants and subcommand dispatch

---

## Phase 2 — Flag normalisation

- [x] `normaliseArgs()` rewrites `/flag` / `/flag=value` tokens to `--` form before `flag.Parse()`
- [x] Handles boolean, `=value`, and space-separated value flags
- [x] Unit test asserting normalised output (`main_test.go`)

---

## Phase 3 — File walking (`files.go`)

- [x] Directory walker reused from `../exif2xlsx/`, parameterised by `root` and `extensions`
- [x] Case-insensitive extension matching (`.JPG` == `.jpg`)
- [x] Test against a temp directory with dummy files (`files_test.go`)

---

## Phase 4 — XMP segment handling (`xmp.go` / `jpeg.go`)

The core of the tool. Implemented, though the function decomposition differs from the
original sketch: JPEG segments are parsed/rewritten via `parseJPEG` / `writeJPEG`
(`jpeg.go`), and the XMP orchestration lives in `ParseXMPFromJPEG` / `CleanXMPInJPEG`
(`xmp.go`), rather than the originally-named `findXMPSegment` / `replaceXMPSegment`.

- [x] Locate the XMP APP1 segment in raw JPEG bytes (`parseJPEG` + `isXMPSeg`)
- [x] `parseXMP` unmarshals the XMP XML (stdlib `encoding/xml`) into `XMPData`
- [x] `cleanXMP` applies replacement values; `xmpMM:History` entries have their
      `stEvt:softwareAgent` zeroed without deleting the history entries
- [x] `marshalXMP` serialises back to XML, length-preserved via `adjustPadding`
- [x] Splice the new segment back into the JPEG byte stream (`writeJPEG`)
- [x] Independently testable with JPEG/XMP fixtures (`xmp_test.go`)

**Length:** shorter cleaned XML is whitespace-padded (`adjustPadding`) to preserve
segment length and avoid rewriting downstream JPEG offsets.

---

## Phase 5 — Config file (`config.go`)

- [x] `Config` struct with a `[replacements]` table mapping field names to strings
- [x] `loadConfig(path)` using `github.com/BurntSushi/toml`
- [x] No config path → default `Config` with all replacements `""`
- [x] Recognised-key handling (`config_test.go`)

---

## Phase 6 — `check` command

- [x] Walks the target directory with the file walker
- [x] Per file: open, find XMP, parse, report presence/value of each target field
- [x] Tabular output, one file per line
- [x] Honours `/ext` filter
- [x] Summary line (files scanned, files with Adobe metadata)

---

## Phase 7 — `clean` command

- [x] Walks the target directory
- [x] `/dry-run`: computes and prints what would change, skips write (`printDryRun`)
- [x] `/backup`: copies `file.jpg` → `file.jpg.bak` before modifying (`copyFile`)
- [x] Read → find → parse → clean → rewrite segment → write back in place
- [x] Per-file status and end-of-run summary

---

## Phase 8 — Polish

- [x] `printHelp()` lists both `/` and `--` flag forms
- [x] `--version` / `/version` prints version, build, date
- [x] On Windows, prints "Press <Enter> to close." before exit
- [x] Clean exit codes (0 success / 1 error)

---

## Phase 9 — Build & release  *(remaining)*

- [x] `go build` produces a working binary
- [x] `GOOS=windows GOARCH=amd64 go build -o tidy-exif.exe .` works from Linux *(verified 2026-06-19)*
- [x] `make build-arm64` (`GOOS=linux GOARCH=arm64`) cross-compiles a static binary from Linux *(2026-06-20; pure Go/no cgo, no need to build on the Pine64)*
- [x] Test against real Lightroom-exported JPEGs *(2026-06-19; found + fixed the attribute-form history bug)*
- [x] `make dist` packages Linux amd64/arm64 (`.tar.gz`) + Windows (`.zip`) archives, each bundling the binary, `LICENSE`, and `README.md` *(2026-06-20)*
- [x] Tag `v0.1.3` (annotated, local) + `make dist` archives built *(2026-06-20)*
- [x] Push the tag to Codeberg (`git push origin v0.1.3`) + upload the Linux/Windows archives to the release
- [x] Move hosting to GitHub: module path `github.com/elkarrde/tidy-exif`, exifscalpel bumped to v0.3.1 *(2026-09-21)*
- [x] Tag `v0.1.4`, push to GitHub, publish the GitHub release with all three `make dist` archives *(2026-09-21)*

---

## Phase 10 — Exif Software tag *(done 2026-06-19)*

Added during real-file smoke testing: Adobe also writes the Exif IFD0 Software
tag (0x0131), which the XMP-only cleaner left behind.

- [x] `exif.go` — parse TIFF/IFD0, read + length-preserving in-place clean of Software (0x0131)
- [x] Adobe-only gate (`isAdobeSoftware`) so camera/scanner Software (VueScan, firmware) is preserved
- [x] `inspect.go` — `InspectJPEG` / `CleanJPEG` unify XMP + Exif in one parse/write
- [x] `check`/`clean`/dry-run report and clean the Exif Software tag
- [x] `Software` config key; regression tests for attribute-form history + Exif

---

## Phase 11 — Windows right-click app *(v0.2.0, 2026-12-05)*

- [x] `internal/tidy` — shared per-file work + `Version`; CLI uses it
- [x] `internal/setup` + `internal/shellmenu` copied from kmd-exif (per-user install, HKCU verbs on `.jpg`/`.jpeg`, folders, folder background; Send To)
- [x] `internal/winui` — message boxes, folder picker, `Gather` (one batch from Explorer's per-file launches)
- [x] `cmd/tidy-exif-win` → `tidy-exif.exe` (`-H=windowsgui`): check, confirm once, clean, report; `-install` / `-uninstall`
- [x] Self-installing `tidy-exif-setup-<v>.exe` (`setup.IsSetupName`), replacing the zip's `.bat` wrappers; Windows CLI renamed `tidy-exif-cli.exe`
- [x] Release shape: one Windows zip with the setup exe, the CLI, `LICENSE`, `README.md`
- [x] asInvoker / Common Controls 6 / per-monitor-DPI manifest in the `.syso`
- [x] Wine smoke test (install, batching, clean, uninstall)
- [x] Test on real Windows 10 Explorer *(owner, 2026-12-05: works)*
- [x] Test 15+ file selections *(owner, Windows 10, 2026-12-05: works)*
- [x] Test on Windows 11 *(owner, 2026-12-05: works; uninstall flashed a ping console)*
- [x] Fix the uninstall console flash (`CREATE_NO_WINDOW` without `DETACHED_PROCESS`)
- [x] Setup file on real Windows 10 *(owner, 2026-12-05: works)*
- [x] Setup file on Windows 11 *(owner, 2026-12-05: works)*
- [x] Icon → `.syso` (kmd-exif's `make_icon.go`; original shredded-picture pixel art)
- [x] `wine-check.sh` (39 checks from 0.3.0, installs through the setup file)
- [x] Windows texts say "vendor metadata", not "Adobe"
- [x] Release v0.2.0 (tag, `make dist`, `gh release create`) *(2026-12-05)*

---

## Phase 12 — Right-click settings *(v0.3.0, 2026-12-06)*

- [x] `internal/tidy/config.go`: `LoadConfig` (shared), `UserConfigPath`, `EnsureUserConfig`, inert template
- [x] Right-click app: uses the settings file, names it in the confirm box, stops on errors / unknown keys
- [x] `-settings` + Start-menu *tidy-exif settings* (Notepad); uninstall keeps the file and says where
- [x] CLI unchanged: `--config` only
- [x] winkit: `setup.App.Shortcuts`, `winui.OpenInNotepad`, settings convention
- [x] `tidy.NeedsClean`: a replacement already in place isn't offered for cleaning again (found by the Wine check)
- [x] `wine-check.sh` with the settings checks: 39/39, twice
- [x] Real Windows: update over 0.2.0, settings shortcut + Notepad, default emptying, a replacement value written (and not re-offered), a typo stops the run, uninstall keeps the file; CLI *(owner, 2026-12-05: all work)*
- [x] Site: the Config section mentions the settings file *(tidy-exif-web bece1ae, 2026-12-06)*
- [x] Release v0.3.0 (tag, `make dist`, `gh release create`) *(2026-12-06)*

---

## Next

- [ ] CLI `check` counts replacement values as Adobe metadata: after `clean --config` with e.g.
      `CreatorTool = "darkroom"`, `check` still lists the file. Give `check` `--config` and use
      `tidy.NeedsClean(report, cfg.Replacements)` (as the right-click app does) for the count and the
      per-file verdict; without `--config`, behaviour stays as now

### Move onto winkit *(planned 2026-12-06, not started)*

tidy-exif's `internal/{setup,shellmenu,winui}` were the source of winkit; moving
back onto it is the first real use of winkit's generalised `App` / `Menu` code
(unproven until an app ships on it). Users see no change; every name Windows
already knows must stay identical, or an update over 0.3.0 leaves leftovers:
ARP key + `DisplayName`, the verb and its label, the Start-menu folder and the
three shortcut names, the Send To text, `%LOCALAPPDATA%\Programs\tidy-exif`,
`%APPDATA%\tidy-exif\tidy-exif.toml`.

Decide first — how tidy-exif (public) gets winkit (private, untagged):
1. tag winkit `v0.1.0` and make it public *(recommended; MPL-2.0 anyway, lapis
   plans the same)*;
2. vendor it (`go mod vendor`): works with winkit private, but the copy is public;
3. `replace => ../winkit`: a public clone no longer builds; interim only.

Also: zip licence `LICENSE` → winkit `winzip`'s `LICENSE.txt` (CRLF)? And
version: no user change, so 0.3.1, or fold into 0.4.0 with the CLI `check` fix.

- [ ] winkit: tag `v0.1.0`; publish or vendor (per the decision)
- [ ] Name diff before switching: dump today's names/values (verb, ARP values,
      shortcuts, Send To) and winkit's from the `setup.App` / `shellmenu.Menu`
      values; fix any difference first
- [ ] Switch `cmd/tidy-exif-win` to winkit (`App` with `Shortcuts` for
      *tidy-exif settings*, `LegacyExeNames` / `LegacySendTo` from
      `internal/setup`); delete `internal/{setup,shellmenu,winui}`
- [ ] `make_icon.go` → winkit `cmd/winres` (Makefile, release skill,
      CLAUDE.md); new `.syso` shows the same version, description, manifest;
      optionally `cmd/winzip` for `make dist`
- [ ] gofmt, vet (host + Windows), tests; `wine-check.sh` 39/39 plus a new
      check: install 0.3.0 → update → uninstall leaves only the settings file
- [ ] Real Windows: update over 0.3.0, right-click, settings, uninstall
- [ ] Docs: CLAUDE.md architecture, STATUS; winkit's STATUS: generalised code
      proven in a shipped app
- [ ] Release (`/release`)

---

## Open decisions (resolved)

- Extensions: `jpg,jpeg` only (no TIFF)
- Default action: empty all fields (zero-length string)
- Backup: opt-in via `/backup` flag, not default (the right-click app makes none; it asks before writing)
- Config: TOML, optional; no config = empty everything
- Flag style: both `/` and `--` accepted
- In-place modification: yes, with optional backup
- **EXIF library: none** — `goexif` was dropped in favour of a hand-rolled parser
