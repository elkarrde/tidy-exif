# Status

*Last updated: 2026-12-06*

| Field | Value |
|:--|:--|
| Phase | v0.3.0 released (right-click settings file) |
| Version | v0.3.0 — [GitHub release](https://github.com/elkarrde/tidy-exif/releases/tag/v0.3.0) |
| Build | passing |
| Tests | passing |
| Deployed | released 2026-12-06 — [v0.3.0 on GitHub](https://github.com/elkarrde/tidy-exif/releases/tag/v0.3.0) with all three archives attached; the site is live at <https://iso3200.org/tidy-exif/> |
| Blocker | none |

## Notes

**Next (planned 2026-12-06, not started):** move the Windows code onto winkit
(plan and the open dependency decision in TODO.md, "Move onto winkit"), and
make the CLI `check` aware of replacement values.

**v0.3.0 released (2026-12-06): settings for the right-click app.**
`%APPDATA%\tidy-exif\tidy-exif.toml` (same format as `--config`), created on
request from an inert template (`-settings`, Start menu → *tidy-exif
settings*, opens Notepad). Used when present and named in the confirm box; a
syntax error or unknown key stops before writing; kept by updates and
uninstall. The CLI still reads only `--config`. Config loading moved to
`internal/tidy` (unknown `[tables]` are now reported too). winkit gained the
generic parts (`setup.App.Shortcuts`, `winui.OpenInNotepad`). The Wine check
caught a real bug on the way: a replacement value counted as vendor metadata,
so the file was offered for cleaning on every right-click; the app now asks
`tidy.NeedsClean` (each field against its wanted value). `wine-check.sh`:
39/39, twice. Owner-tested on real Windows (2026-12-05): update over 0.2.0,
the settings shortcut and Notepad, default emptying, a replacement written and
not re-offered, a typo stopping the run, uninstall keeping the file, and the
CLI; all work. Before tagging: gofmt, vet (host + Windows) and tests clean;
the right-click app unchanged since the tested zip. CLI build 5, 2026-12-06.
The site's Config section was updated the same day (tidy-exif-web bece1ae). (The CLI's
`check` still reports replaced values as Adobe metadata, as before.)

**v0.2.0 released (2026-12-05).** The Windows right-click app ships in the
Windows zip as `tidy-exif-setup-0.2.0.exe` (installs itself per-user), next to
`tidy-exif-cli.exe`, `LICENSE` and `README.md`. Before tagging: gofmt, vet (host
+ Windows) and tests clean; `wine-check.sh` 27/27; owner-tested on Windows 10
(incl. 15+ files) and Windows 11. CLI build 4, 2026-12-05.

The `check` and `clean` commands are implemented; `go build`, the Windows
cross-compile, `go test`, and `go vet` all pass. Real-JPEG smoke test **done**
(2026-06-19) against 20 Lightroom/Photoshop exports — see below.

Smoke test surfaced and fixed two bugs: history `stEvt:softwareAgent` is written
in **attribute** form by Lightroom/Photoshop, but the parser/cleaner only handled
the element form, so Adobe history agents were silently missed. Also **extended**
the tool to clean the Exif IFD0 Software tag (0x0131), gated to Adobe-only values
so camera/scanner Software (e.g. VueScan) is preserved. Verified end-to-end:
length-preserving, output decodes as valid JPEG, all Adobe signatures removed.

Note: the planned `goexif` dependency was dropped — the tool is hand-rolled over
raw JPEG bytes with only `BurntSushi/toml` as a third-party dep. Only release
tasks (tag + binaries) remain.

Repo reorganized (2026-06-20) to a lapis-style layout: CLI in `cmd/tidy-exif/`
(`package main`), metadata engine in `internal/meta/` (`package meta`) — the latter
is what will extract into the `exifscalpel` library. Build/vet/tests green after the
move; behavior unchanged.

Added `make dist` (2026-06-20): builds all targets and packages MPL-2.0-compliant
release archives in `dist/` — `tidy-exif-<version>-linux-amd64.tar.gz`,
`tidy-exif-<version>-linux-arm64.tar.gz`, and
`tidy-exif-<version>-windows-amd64.zip`, each bundling the binary plus `LICENSE`
and `README.md`. Version is read from `cmd/tidy-exif/main.go`.

Added 64-bit ARM Linux target (2026-06-20): `make build-arm64`
(`GOOS=linux GOARCH=arm64`), now also packaged by `make dist`. Pure Go / no cgo,
so it cross-compiles to a static binary from the amd64 host — verified building
clean, no need to compile on the Pine64.

Released `v0.1.3` on 2026-06-20: tag pushed and all three `dist/` archives
(linux-amd64, linux-arm64, windows-amd64) attached to the Codeberg release. The
`tidy-exif-web` site went live at <https://iso3200.org/tidy-exif/> and serves
those download links.

**Unreleased work on `main` (2026-09-20).** Five commits since the tag moved the
metadata engine onto the `exifscalpel` library: `internal/meta/xmp.go` and
`jpeg.go` are gone and `exif.go` is largely gutted, with `inspect.go` now driving
the shared primitives (net −874/+309 lines). Build, `go test ./...`, and `go vet`
are all green on that state, but the `version` constant in
`cmd/tidy-exif/main.go` is still `0.1.3`, so the next release must bump it. Note
`go.mod` still pins `exifscalpel v0.1.0` while the library is at v0.3.1 — worth
re-vendoring before cutting the next tag.

`TODO.md` remains stale: every box is unchecked although phases 1–8 shipped.

**Moved to GitHub, released `v0.1.4` (2026-09-21).** Codeberg restricts
LLM-assisted projects, so hosting moved to <https://github.com/elkarrde/tidy-exif>:
the module path is now `github.com/elkarrde/tidy-exif` (the `exifscalpel`
dependency stays on Codeberg for now), and `exifscalpel` was bumped v0.1.0 → v0.3.1.
`v0.1.4` ships the exifscalpel migration above; build, tests, vet, and a real-JPEG
smoke test (20 files, 6 cleaned, byte-lengths preserved, all decode) are green. The
three `make dist` archives are attached to the GitHub release, and the site links
to them.

**Windows right-click app, unreleased (2026-12-05) — version bumped to 0.2.0.**
New `cmd/tidy-exif-win` → `tidy-exifw.exe` (`-H=windowsgui`) beside the
unchanged console `tidy-exif.exe`; `make dist`'s Windows zip now carries both
plus `install.bat`/`uninstall.bat` and `README.txt`. `internal/setup` and
`internal/shellmenu` are copied from kmd-exif (themselves from contextexif);
`internal/winui` gathers Explorer's per-file launches into one batch; the
shared per-file code moved to `internal/tidy`, which also holds `Version` now
(the Makefile reads it there). Adds `golang.org/x/sys` v0.30.0.
`go test ./...`, `go vet` (Linux and `GOOS=windows`) green. **Wine smoke test
passed** (Wine 11): install writes the verbs/ARP entry/Send To; five
simultaneous launches (4 files + 1 folder) → one confirmation, 4 of 6 files
cleaned at unchanged length, ExifTool diff shows only the Adobe fields
changed; "nothing to do" path; uninstall removes keys and the install dir.
**Tested by the owner on Windows 10 (2026-12-05): works as expected,
including selections of 15+ files.** On **Windows 11** (same day) install, use
and uninstall work, but uninstall flashed a "Pinging 127.0.0.1" console: the
self-delete step started cmd.exe with `CREATE_NO_WINDOW | DETACHED_PROCESS`, and
Windows ignores the former with the latter, so ping got a visible console. Fixed
(`CREATE_NO_WINDOW` only); needs a re-check on real Windows — Wine can't show
console windows. The same bug was in contextexif and kmd-exif; fixed and pushed
in all three.

**The setup file replaces the zip + `.bat` (2026-12-05).** The `.bat` wrappers
flashed a console of their own, so they're gone: the right-click app ships as
`tidy-exif-setup-<v>.exe`, which installs itself when launched bare under a name
containing the word "setup" (`setup.IsSetupName`; a renamed file still offers
to install, as the app always did) and asks to update when already installed.
The setup file ships inside the Windows zip, beside the CLI, licence and
README (the owner's call, and winkit's release shape). Installed name is now
`tidy-exif.exe` (an old `tidy-exifw.exe` is removed on install); the Windows
CLI is `tidy-exif-cli.exe`. The `.syso` gained an RT_MANIFEST: asInvoker (so a
"setup" name can never trigger elevation), Common Controls 6, per-monitor DPI.
`wine-check.sh`: 27/27 under Wine 11, installing through the setup file.
Owner, 2026-12-05: works on Windows 10 and Windows 11.

Same day: the smoke test became `./wine-check.sh` (24 checks, all pass under
Wine 11); the Windows texts say "vendor metadata" (menu: "Remove vendor
metadata (tidy-exif)"; install/uninstall also remove the old "(remove Adobe
metadata)" Send To entry); icon added — an original pixel-art "picture through a
shredder" in the BeOS R5 style, drawn by `docs/icon/make-icons.py` (16 px by
hand, 32 px in code, 48/256 nearest-neighbour blow-ups) and embedded with version
info via `cmd/tidy-exif-win/make_icon.go` from kmd-exif. (A BeOS Recycle Bin
icon was used briefly and dropped: Be's artwork, not ours to license.)
