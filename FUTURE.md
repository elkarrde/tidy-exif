# FUTURE — tidy-exif

Exploratory / not-yet-scheduled work. Captured for later; nothing here is committed
to a release.

---

## Windows: right-click (Explorer context menu) integration

> **Built 2026-12-05 (v0.2.0, unreleased)** as Tier 2 with the *two exes* option:
> the right-click app (`cmd/tidy-exif-win`, installed as `tidy-exif.exe`) beside
> the console `tidy-exif-cli.exe`, released as a self-installing
> `tidy-exif-setup-<v>.exe` (in the zip beside the CLI; no `.bat`), verbs on `.jpg`/`.jpeg` + folders + folder
> background, Send To, and single-instance aggregation (`internal/winui.Gather`).
> Right-click clean asks once and keeps no `.bak`. Menu label "Remove vendor
> metadata (tidy-exif)"; shredded-picture icon. Works on Windows 10, 15+ file
> selections included (owner, 2026-12-05); `./wine-check.sh` covers the rest.
> Works on Windows 11 too (owner, 2026-12-05). Still open from below: the
> shared "EXIF…" cascade.

**Goal:** let Windows users run tidy-exif by right-clicking a JPEG (or a folder)
in Explorer — the platform-native idiom — instead of using the CLI. Linux/macOS
stay CLI; the friction is specifically a Windows-user expectation.

### How it works (the mechanism)

A right-click action is a *shell verb* registered in the registry; Explorer just
launches the exe with the file/folder path. No core logic changes — the existing
subcommands map directly:

- **File verb** → `tidy-exif.exe clean "%1" --backup` (and/or a `check "%1"` entry)
- **Folder verb** → `tidy-exif.exe clean --dir "%1"` — natural fit for batch.

Registry location (per-user, no admin):
```
HKCU\Software\Classes\SystemFileAssociations\.jpg\shell\TidyExifClean\command
   (Default) = "C:\Program Files\tidy-exif\tidy-exif.exe" clean "%1" --backup
```
`HKLM`/`HKCR` is machine-wide but needs elevation. Add an icon, a friendly label,
and optionally gate behind Shift+right-click (`Extended` value). Repeat for `.jpeg`.

### Three constraints that shape the work

1. **Windows 11 menu split.** Classic registry verbs are demoted to "Show more
   options" (legacy menu). The *main* Win11 menu requires a packaged app (MSIX)
   implementing `IExplorerCommand` — a COM shell extension (not Go; C++/C#/Rust
   that shells out to the Go exe).
2. **Console window.** A console exe launched from Explorer pops a black window;
   the current `waitIfWindows` "Press Enter to close" pause makes it linger. For a
   native feel, build a GUI-subsystem variant (`-ldflags -H=windowsgui`) and report
   via MessageBox/toast instead of stdout. This is the main CLI-vs-app design fork.
3. **Multi-select.** Static verbs launch the exe once *per selected file* (50 files
   → 50 processes/toasts). Single-process multi-file handling needs a real COM
   `IContextMenu`/`IExplorerCommand` extension. Pragmatic dodge: use the folder verb
   for batch; keep the file verb for one-offs. **Confirmed on real Windows
   2026-09-24** — see "Multi-select findings" below.

### Decision: one dual-use exe (console CLI + right-click GUI)  *(2026-09-24)*

Decided to build it (not scheduled yet). A PE binary is *either* console or GUI
subsystem, never both, so the options were:

- **Console exe + launch-context detection** *(chosen)* — the CLI stays exactly as
  it is (stdout, pipes, exit codes, the prompt waits). The registry verb passes an
  explicit flag (e.g. `clean --shell "%1"`); a double-click is detected with
  `GetConsoleProcessList` (we are the only process on our console). In both cases
  hide the console immediately (`ShowWindow(GetConsoleWindow(), SW_HIDE)`) and
  report via MessageBox; a bare double-click offers `-install` like contextexif.
  Cost: a split-second console flash, since Windows creates the console before any
  of our code runs. Side fix: `waitIfWindows` then pauses only when we own the
  console — today it also pauses inside `cmd`.
- **GUI exe + `AttachConsole(ATTACH_PARENT_PROCESS)`** — rejected: `cmd` returns
  the prompt immediately and output lands after it; a poor CLI.
- **Two exes from one source** *(judged a good option too, 2026-09-24)* — like
  `python.exe`/`pythonw.exe`: `tidy-exif.exe` (console) plus `tidy-exifw.exe`
  (`-H=windowsgui`) for the registry verbs and Send to. No flash at all, no
  launch-context guessing; costs one extra Makefile line and a second file in the
  zip. Pick between this and the single exe when the work is scheduled.

Work items: positional file paths for `check`/`clean` (today `--dir` only);
`-install`/`-uninstall` ported from contextexif's `internal/setup` +
`internal/shellmenu` (per-user copy under `%LOCALAPPDATA%\Programs`, HKCU verbs
for `.jpg`/`.jpeg`, folder verb, Settings → Apps entry — ideally straight into the
shared cascade package below); Windows-only MessageBox reporting; decide whether
the right-click clean defaults to `--backup`. Adds `golang.org/x/sys/windows`
(pure Go, already used by contextexif) for the registry.

### Multi-select findings  *(tested on Windows with contextexif, 2026-09-24)*

contextexif registers its verb with `MultiSelectModel = Document`, and its
`docs/DESIGN.md` claims that makes Explorer invoke the exe **once with all
selected paths**. Real Windows says otherwise:

- **≤ 15 files selected → one process per file** (one "Select exactly one JPEG."
  dialog per file). `Document` does *not* batch the paths into one argv.
- **≥ 16 files → the verb is not shown at all.**
- **Launch order depends on where in the selection you right-clicked**, not on
  the selection's own order — so nothing may rely on argv order across launches.
- Still to record: whether a `.jpg` + `.jpeg` mix splits, and whether
  `MultiSelectModel = Player` keeps the verb visible past 15 (expected: yes, but
  still one process per file).

So a static registry verb can never hand tidy-exif the whole selection in one
process. Ways to still get one clean run with one summary, all pure Go:

1. **Single-instance aggregation** — the first process becomes the collector
   (named mutex + named pipe); later processes send their path and exit; the
   collector waits until ~300 ms pass with no new path, then cleans the batch and
   shows one MessageBox. Works with the normal right-click verb.
2. **"Send to" shortcut** — a shortcut in `shell:sendto` receives the whole
   selection in one argv, with no 15-item limit (only the ~32K command-line cap).
   The installer just drops a `.lnk`. Lives under "Send to", not top-level.
   **Judged a valid, elegant fit (2026-09-24)** — it sidesteps per-file launches,
   the 15-item cap and the ordering issue in one move, with no aggregation code.
   Likely the primary batch path, with the right-click verb for one-offs.
3. **Folder verb** — right-click a folder to clean everything in it; the reliable
   batch path regardless.

(contextexif's `docs/DESIGN.md` §"Context menu / invocation rules" was corrected
to match on 2026-09-24; its single-file behavior itself is unaffected.)

### Distribution reality

The bare `.exe` is not enough for non-technical users — they expect an installer
that places the exe and writes the registry keys. Low-friction: **Inno Setup** or
**NSIS** (both write verbs + uninstaller easily). Avoiding SmartScreen "unknown
publisher" warnings (and MSIX) effectively needs an **Authenticode code-signing
certificate** — an annual cost to budget for.

### Tiers of effort

#### Tier 1 — Registry verbs + Inno Setup installer  *(low effort)*
- Installer places `tidy-exif.exe` and writes per-user `SystemFileAssociations`
  verbs for `.jpg`/`.jpeg` (file: check + clean-with-backup) and a folder verb for
  batch. Icon included; uninstaller removes keys.
- Lives under "Show more options" on Win11. Console window still flashes unless the
  GUI build (Tier 2) is also done. **No new application code** beyond the installer
  script.

#### Tier 2 — + GUI-subsystem build + toast/dialog feedback  *(medium effort)*
- Build a windowless variant (`-H=windowsgui`); replace console output with a
  MessageBox or toast ("Cleaned 3 files, 1 skipped"). No black window.
- Folder verb covers batch cleanly; sensible silent defaults (e.g. `--backup`).
- Still the legacy menu on Win11 (acceptable).

#### Tier 3 — MSIX + `IExplorerCommand` shell extension + signing  *(high effort)*
- Native COM shell extension (C++/C#/Rust front-end shelling out to the Go engine)
  packaged as MSIX and code-signed.
- Gets top-level Win11 context-menu placement and proper multi-select handling in a
  single process. Dynamic enable-disable becomes possible. (Static submenus do
  *not* need this tier — see the shared cascade below.)
- Only worth it if Win11 primary-menu placement or large multi-selects become real
  user complaints.

### Recommendation

- **Tier 2 is the correct level of effort** — it removes the console-flash, the
  single biggest UX wart, and delivers a result that feels like a real Windows app.
- **Tier 1 is the realistic near-term goal — do this soon.** It captures ~80% of
  the perceived value (it's in the right-click menu, an installer sets it up) for
  very little work and zero changes to the app itself. Ship Tier 1, then layer
  Tier 2's GUI build on top.
- **Tier 3 is deferred** unless specific complaints justify it.

### Synergy with exifscalpel

This pairs naturally with the `exifscalpel` library extraction (now its own repo
at `../exifscalpel/`; see its `exifscalpel-HANDOFF.md`): once the core logic is a
library, a CLI exe and a thin
Windows GUI/shell wrapper become equally cheap front-ends over the same engine —
making Tier 2 (and even Tier 3's exe-behind-a-shell-ext) materially easier.

### Shared "EXIF…" cascade with sibling tools  *(plan, 2026-09-22)*

**Idea:** tidy-exif is one of several small EXIF/XMP tools with the same
right-click workflow (`../contextexif/` already ships it). Instead of each tool
adding its own top-level entry, group them under one cascading menu item —
**EXIF… → Tidy, Lapis, Show, Complete** (names are working titles) — with every
submenu item launching its own separate executable.

**Verdict: sound.** Windows supports static cascades natively, per-user, with the
same registry mechanism contextexif already uses (Tier 1 level — no COM, no MSIX):

```
HKCU\Software\Classes\SystemFileAssociations\.jpg\shell\exiftools
    MUIVerb     = "EXIF…"          ← parent label
    SubCommands = ""               ← marks it as a cascade
    Icon        = …
    shell\
        tidy\      (default)="Tidy"   Icon=…   command\ = "…\tidy-exif.exe" …
        lapis\     (default)="Lapis"  …        command\ = "…\lapis.exe" "%1"
        show\      (default)="Show"   …        command\ = "…\contextexif.exe" "%1"
        complete\  …
```

Each child verb has its own command and icon, so "one exe per item" is the natural
shape. Repeat under `.jpeg` (and `Directory\shell` for folder-capable tools — the
set of items may differ per file type).

**Why separate exes (not one launcher):** independent release cycles, sizes, and
dependencies per tool; a bug in one can't break the others; every tool stays usable
as a standalone CLI. The alternative — a single `exif.exe` with subcommands — gets
one installer and no ownership problem, but couples all tools' releases. Since the
tools already live in separate repos, keep separate exes.

#### Plan

1. **Prototype tidy-exif's right-click invocation first** (riskiest part — see
   multi-select below). Tidy's CLI is `--dir`-based today; it needs to accept file
   paths as positional arguments, and the multi-select behavior must be verified on
   real Windows for the chosen `MultiSelectModel`, including the >15-item case
   (Explorer hides verbs on large selections unless a model is set).
2. **Extract a shared `shellmenu` Go package** from contextexif's
   `internal/shellmenu` (~160 lines excl. tests; `keys.go` is pure string
   builders, `register_windows.go` the syscalls). Generalize it to register a child
   verb under the common parent. Every tool imports it, so the parent key name,
   label, and add/remove rules live in one place.
3. **Parent-key ownership rules** (in that package): install = create the parent if
   missing, then add own child (idempotent); uninstall = remove own child, then
   delete the parent only if no children remain. Without this, uninstalling one tool
   either wipes the menu for all or leaves an empty "EXIF…" entry.
4. **Migrate contextexif** from its top-level "Copy image metadata" verb to a child
   of the cascade (its uninstaller must also clean up the old top-level key).
5. **Add tidy-exif** as a child: file items for `.jpg`/`.jpeg`, plus a folder item
   under `Directory\shell` for batch. Pairs with Tier 2 (GUI build) so no console
   window flashes.
6. Other tools (Lapis, Complete, …) join by importing the package — no changes to
   the existing ones.

#### Open questions / constraints

- **Selection contracts differ.** contextexif is deliberately single-file (rejects
  multi-select with a dialog); Tidy wants many files or a folder. Static verbs'
  multi-select handling is limited (see constraint 3 above) — the folder verb is
  the pragmatic batch path.
- **Windows 11:** the cascade lives under "Show more options", same as any registry
  verb (contextexif already does). If Tier 3 ever happens, grouping helps: one
  entry to port to `IExplorerCommand` instead of four.
- **Installer:** separate per-tool installers each need the shared rules above; a
  combined "EXIF tools" installer is possible later but not required.
- Final menu label and item names are still open (`EXIF…` is a placeholder).

---

## Browser version (WASM) — clean in the browser, no upload  *(decided, not scheduled; 2026-09-24)*

**Goal:** a page on the site (e.g. `iso3200.org/tidy-exif/app/`) where someone
drag-drops JPEGs and they are checked/cleaned **in the browser** — the file never
reaches our server. Reaches Mac/Linux/Windows users with no install.

### Feasibility (probed 2026-09-24)

The engine compiles to `GOOS=js GOARCH=wasm` **unchanged**: a ~20-line
`syscall/js` wrapper around `meta.CleanJPEG` built with the standard toolchain
(`-ldflags="-s -w"`) is **2.9 MB raw / 0.82 MB gzipped** — fine if lazy-loaded on
first drop. TinyGo might shrink it; untried.

### Design notes

- **Header-only processing** (same finding as contextexif's `docs/WEB.md`):
  everything tidy-exif edits lives before `SOS`, and every edit is
  length-preserving. So slice the first ~128 KB, clean that in WASM, and assemble
  the output as `new Blob([cleanedHeader, file.slice(headerLen)])` — a 24 MB scan
  is never read into memory. To verify: that `CleanJPEG` tolerates a buffer
  truncated after the header; may need a small `HeaderLen`-style helper.
- **Saving:** Chromium's File System Access API can overwrite the original in
  place (like the CLI); Firefox/Safari fall back to a download — single file
  directly, a batch as a zip. Show a `check`-style report ("Lightroom Classic 13.1
  in XMP + EXIF") before writing.
- **Where things live:** the WASM entry point here (e.g. `cmd/tidy-exif-wasm`,
  `make wasm`); the page in `../tidy-exif-web` (a new page beyond the design —
  record it there as a deliberate deviation). The shared host needs
  `AddType application/wasm .wasm` in `.htaccess` for `instantiateStreaming`.

### Anonymous debug log — keep the privacy promise literally true

- Endpoint: a tiny PHP script on iso3200.org appending one JSON line per event,
  sent with `navigator.sendBeacon`.
- **Log:** tool version, browser family, file-size bucket, which fields were found
  and the Adobe values themselves, outcome/error.
- **Never log:** filenames (often contain people's/clients' names), GPS, camera
  serials, any other metadata, any image bytes.
- **IP caveat:** even if the script drops it, the shared host's access log records
  the IP of every beacon, and an IP is personal data under GDPR. The page needs a
  short, honest note, plus a visible "send anonymous diagnostics" toggle (default
  on/off still to decide).

### Next step when scheduled

Prototype: the WASM entry point + a bare drop page, to prove the header-only save
on a real file before any design work.

---

## Report film-scan (AnalogExif) metadata via `xmp.ReadProperties`

**Goal:** surface the structured film-photography metadata that scanning tools
(ExifNotes / AnalogExif) write into a JPEG's XMP packet — film stock, developer,
lens, scanner — in tidy-exif's `check` output. This is *read-only reporting*, not
scrubbing: these fields are worth showing, not removing. The `clean` path is
untouched.

### Why

AnalogExif writes a cleaner, structured copy of these fields to XMP than to the EXIF
`UserComment` text blob — and some (lens, scanner, scanner software) appear *only*
in XMP, not in the EXIF block at all. exifscalpel **v0.3.1** added
`xmp.ReadProperties` precisely for this: read arbitrary scalar XMP properties by
namespace URI + local name (prefix-independent), with no built-in vocabulary — the
*policy* (which namespaces/fields count as "film metadata") stays here in tidy-exif.

### Fields (the tidy-exif policy)

Namespaces:
- AnalogExif — `http://analogexif.sourceforge.net/ns/`
- aux (Adobe) — `http://ns.adobe.com/exif/1.0/aux/`

Fields seen on real scans (`../masterdata/testdata/Scan-*.jpg`):
`AnalogExif:Film`, `FilmMaker`, `FilmType`, `FilmAlias`, `DevelopProcess`,
`Developer`, `DeveloperMaker`, `DeveloperDilution`, `DevelopTime`, `ExposureNumber`,
`Scanner`, `ScannerMaker`, `ScannerSoftware`, plus `aux:Lens`. Start with a focused
subset (`Film`, `FilmMaker`, `Developer`, `Lens`, `Scanner`) and grow as useful.

### Where it plugs in

- `internal/meta/inspect.go` — add a film field to `FileReport` (e.g.
  `Film map[xmp.Property]string`, or a small typed struct). In `InspectJPEG`, on the
  XMP segment (alongside the existing `xmp.Parse`), call
  `xmp.ReadProperties(seg.Data, filmWant)` where `filmWant` is a package-level
  `[]xmp.Property` built from the list above. Read-only: it must **not** affect
  `HasAdobeData()` or the clean path — film metadata is preserved, not Adobe-signature
  scrub scope.
- `cmd/tidy-exif/check.go` — display the film fields. The current table (`#`,
  Filename, CreatorTool, IDs, Hist, EXIF Software) is already wide, so prefer either
  a per-file detail line printed under the row when film metadata is present, or a
  dedicated `--film` / `-f` flag that switches to a film-oriented view. Don't widen
  the default table.

### Notes / constraints

- Depends on exifscalpel **v0.3.1** (published): `go get
  codeberg.org/elkarrde/exifscalpel@v0.3.1` — no new transitive deps (still one
  direct dep + BurntSushi/toml).
- `ReadProperties` returns only *simple scalar* properties; AnalogExif writes its
  fields as scalars on `rdf:Description`, so this fits. Localized/array/struct XMP is
  out of scope (and not used here).
- Its error contract is best-effort: a non-XMP payload errors, but a
  malformed/truncated packet is not reported (whatever parsed is returned). Treat an
  absent field and a parse fault the same — just "not shown."
- Tests: mirror a minimal AnalogExif packet as a programmatic byte-fixture (per the
  no-real-photos rule); use the `Scan-*` files in `../masterdata/testdata` only for
  manual spot-checks.
- Kept separate from cleaning on purpose: this is *preserved* content the user likely
  wants to see; tidy-exif only ever targets Adobe-signature fields.
