#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
#
# wine-check.sh — run the Windows right-click app under Wine, the way it ships
# (tidy-exif-setup-<v>.exe, installing itself as tidy-exif.exe), and check what
# go test can't: the manifest loads; the setup file asks and installs (verbs,
# uninstall entry, Send To) and, run again, offers an update; simultaneous launches (Explorer starts one per
# selected file) gather into one batch with one question; the batch is cleaned
# (judged by the CLI and ExifTool on the host); "nothing to do" is reported;
# -uninstall removes everything. It proves the keys are right, not that
# Explorer honours them — that still needs a Windows box, once per change to
# the registration.
#
#   ./wine-check.sh            (needs Wine >= 9, xdotool, exiftool, a display,
#                               and JPEGs in testdata/ — see JPEGS below)
#
# Wine: $TIDY_EXIF_WINE, else contextexif's assembled tree
# (~/.cache/contextexif-wine/tree, built by its wine-check.sh --setup), else the
# system wine. Works on copies under ~/.cache/tidy-exif-wine; testdata/ is only
# read. It drives the real display: don't touch the mouse or keyboard while it
# runs.
set -uo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORK="${WINE_WORK:-${XDG_CACHE_HOME:-$HOME/.cache}/tidy-exif-wine}"
# winemenubuilder off: otherwise the Start-menu shortcuts the install writes
# become real Linux desktop entries in ~/.local/share/applications.
export WINEPREFIX="$WORK/prefix" WINEDEBUG=-all WINEDLLOVERRIDES="mscoree,mshtml=;winemenubuilder.exe=d"
PASS=0 FAIL=0
ok() { PASS=$((PASS + 1)); printf '  \033[32mPASS\033[0m %s\n' "$*"; }
bad() { FAIL=$((FAIL + 1)); printf '  \033[31mFAIL\033[0m %s\n' "$*"; }
check() { local what="$1"; shift; if "$@"; then ok "$what"; else bad "$what"; fi; }
die() { printf '\033[31mwine-check: %s\033[0m\n' "$*" >&2; exit 2; }
say() { printf '\n\033[1m== %s\033[0m\n' "$*"; }

# JPEGs from testdata/ (no real photographs are committed): three with
# Adobe metadata and one without in the top folder, one of each in sub/.
JPEGS=("CGJ_1075 e.jpg" "P8080273.jpg" "DSC01294 e.jpg" "IMG_0231.JPG")
SUBJPEGS=("PICT0495 e.jpg" "K20D4545.JPG")

wine_ok() { [ -x "$1" ] && [ "$("$1" --version 2>/dev/null | sed -n 's/^wine-\([0-9]\+\).*/\1/p')" -ge 9 ] 2>/dev/null; }
WINE=""
for w in "${TIDY_EXIF_WINE:-}" "$HOME/.cache/contextexif-wine/tree/opt/wine-stable/bin/wine" "$(command -v wine)"; do
	[ -n "$w" ] && wine_ok "$w" && WINE="$w" && break
done
[ -n "$WINE" ] || die "no Wine >= 9 (set TIDY_EXIF_WINE)"
WINESERVER="$(dirname "$WINE")/wineserver"
for t in xdotool exiftool; do command -v $t >/dev/null || die "needs $t"; done
for f in "${JPEGS[@]}" "${SUBJPEGS[@]}"; do [ -f "$REPO/testdata/$f" ] || die "needs testdata/$f"; done

winpath() { echo "Z:$(echo "$1" | tr / '\\')"; }
# A message box is a window titled exactly "tidy-exif".
boxes() { xdotool search --name '^tidy-exif$' 2>/dev/null | wc -l; }
wait_box() { for _ in $(seq 80); do [ "$(boxes)" -ge 1 ] && return 0; sleep 0.25; done; return 1; }
press() { # press <key> on the box — XTEST, not --window: a key sent to a box that
	# closes on key-down never gets its key-up, and Wine then holds it down.
	local w; w=$(xdotool search --name '^tidy-exif$' | head -1)
	xdotool windowactivate --sync "$w" >/dev/null 2>&1; xdotool key "$1"; sleep 0.7
}
adobe_count() { "$WORK/tidy-exif" check --dir "$1" | sed -n 's/.*With Adobe metadata: \([0-9]*\).*/\1/p'; }
USERDIR() { ls -d "$WINEPREFIX"/drive_c/users/*/AppData 2>/dev/null | grep -v '/Public/' | head -1; }

say "Wine: $WINE ($("$WINE" --version))"
mkdir -p "$WORK"
VERSION="$(sed -n 's/^const Version = "\(.*\)"$/\1/p' "$REPO/internal/tidy/tidy.go")"
SETUP="$WORK/tidy-exif-setup-$VERSION.exe"
GOPROXY=off GOOS=windows GOARCH=amd64 go build -C "$REPO" -ldflags "-H=windowsgui" -o "$SETUP" ./cmd/tidy-exif-win || die "build failed"
GOPROXY=off go build -C "$REPO" -o "$WORK/tidy-exif" ./cmd/tidy-exif || die "CLI build failed"
if [ ! -f "$WINEPREFIX/system.reg" ]; then
	echo "creating the Wine prefix (once)…"
	"$WINE" wineboot -i >/dev/null 2>&1; "$WINESERVER" -w
fi
"$WINESERVER" -k >/dev/null 2>&1; sleep 1

say "the exe"
RES="$(cd "$REPO" && go run cmd/tidy-exif-win/make_icon.go -check "$SETUP")"
check "icon, version and manifest resources embedded" bash -c "grep -q RT_GROUP_ICON <<<'$RES' && grep -q RT_MANIFEST <<<'$RES'"

say "the setup file installs"
APPDATA_DIR="$(USERDIR)"
SENDTO="$APPDATA_DIR/Roaming/Microsoft/Windows/SendTo"
INST="$APPDATA_DIR/Local/Programs/tidy-exif"
CFG="$APPDATA_DIR/Roaming/tidy-exif/tidy-exif.toml"
STARTMENU="$APPDATA_DIR/Roaming/Microsoft/Windows/Start Menu/Programs/tidy-exif"
rm -rf "$(dirname "$CFG")" # settings from an earlier run would change every result
mkdir -p "$SENDTO" && : >"$SENDTO/tidy-exif (remove Adobe metadata).lnk" # an earlier build's entry
mkdir -p "$INST" && : >"$INST/tidy-exifw.exe"                           # an earlier build's exe
"$WINE" "$SETUP" &
check "a bare launch of the setup file asks to install (the manifest loads)" wait_box
press Return # Yes
check "install reports in a message box" wait_box
press Return; wait
CLASSES='HKCU\Software\Classes'
for k in 'SystemFileAssociations\.jpg' 'SystemFileAssociations\.jpeg' 'Directory'; do
	check "verb on $k → installed exe, %1" bash -c "'$WINE' reg query '$CLASSES\\$k\\shell\\tidy-exif\\command' 2>/dev/null | grep -q 'Programs\\\\tidy-exif\\\\tidy-exif.exe\" \"%1\"'"
done
check "verb on the folder background uses %V" bash -c "'$WINE' reg query '$CLASSES\\Directory\\Background\\shell\\tidy-exif\\command' 2>/dev/null | grep -q '\"%V\"'"
check "menu label" bash -c "'$WINE' reg query '$CLASSES\\SystemFileAssociations\\.jpg\\shell\\tidy-exif' /ve 2>/dev/null | grep -q 'Remove vendor metadata (tidy-exif)'"
ARP='HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\tidy-exif'
check "Settings → Apps entry, version $VERSION" bash -c "'$WINE' reg query '$ARP' 2>/dev/null | grep -q 'DisplayVersion.*$VERSION'"
check "installed as %LOCALAPPDATA%\\Programs\\tidy-exif\\tidy-exif.exe" test -f "$INST/tidy-exif.exe"
check "earlier tidy-exifw.exe removed" test ! -e "$INST/tidy-exifw.exe"
check "Send To entry" test -f "$SENDTO/tidy-exif (remove vendor metadata).lnk"
check "Start-menu entries: app, settings, uninstall" bash -c "test -f '$STARTMENU/tidy-exif.lnk' && test -f '$STARTMENU/tidy-exif settings.lnk' && test -f '$STARTMENU/Uninstall tidy-exif.lnk'"
check "earlier Send To entry removed" test ! -e "$SENDTO/tidy-exif (remove Adobe metadata).lnk"

say "the setup file again → an update question"
"$WINE" "$SETUP" &
wait_box; press n; wait
check "answering No leaves the install as it was" test -f "$INST/tidy-exif.exe"

say "five simultaneous launches (4 files + 1 folder) → one batch"
D="$WORK/photos"
rm -rf "$D"; mkdir -p "$D/sub"
for f in "${JPEGS[@]}"; do cp "$REPO/testdata/$f" "$D/"; done
for f in "${SUBJPEGS[@]}"; do cp "$REPO/testdata/$f" "$D/sub/"; done
cp "$D/${JPEGS[0]}" "$WORK/original.jpg"
before=$(( $(adobe_count "$D") + $(adobe_count "$D/sub") ))
for f in "${JPEGS[@]}"; do "$WINE" "$INST/tidy-exif.exe" "$(winpath "$D/$f")" & done
"$WINE" "$INST/tidy-exif.exe" "$(winpath "$D/sub")" &
wait_box; sleep 2
check "exactly one question (got $(boxes))" test "$(boxes)" -eq 1
press Return # Yes is the default button
check "result reported" wait_box
press Return; wait
check "all $before files with vendor metadata cleaned" test "$(( $(adobe_count "$D") + $(adobe_count "$D/sub") ))" -eq 0
check "byte length preserved" test "$(stat -c %s "$WORK/original.jpg")" -eq "$(stat -c %s "$D/${JPEGS[0]}")"
check "file without vendor metadata untouched" cmp -s "$REPO/testdata/${JPEGS[3]}" "$D/${JPEGS[3]}"
check "no .bak written" test -z "$(find "$D" -name '*.bak')"
diffs=$(diff <(exiftool -a -G1 -s -x FileModifyDate -x FileAccessDate -x FileInodeChangeDate -x FileName -x Directory "$WORK/original.jpg") \
	<(exiftool -a -G1 -s -x FileModifyDate -x FileAccessDate -x FileInodeChangeDate -x FileName -x Directory "$D/${JPEGS[0]}") | grep '^>' | grep -v 'Software\|HistorySoftwareAgent\|CreatorTool\|MetadataDate\|DocumentID\|InstanceID')
check "ExifTool: only the target fields changed" test -z "$diffs"
[ -z "$diffs" ] || echo "$diffs" | head -5

say "No → nothing written"
cp "$WORK/original.jpg" "$D/again.jpg"
"$WINE" "$INST/tidy-exif.exe" "$(winpath "$D/again.jpg")" &
wait_box; press n; wait
check "answering No leaves the file alone" cmp -s "$WORK/original.jpg" "$D/again.jpg"
rm -f "$D/again.jpg"

say "nothing to do"
"$WINE" "$INST/tidy-exif.exe" "$(winpath "$D")" &
check "an already clean folder is reported" wait_box
press Return; wait

say "settings (%APPDATA%\\tidy-exif\\tidy-exif.toml)"
"$WINE" "$INST/tidy-exif.exe" -settings &
for _ in $(seq 40); do [ -f "$CFG" ] && pgrep -f 'notepad.exe' >/dev/null && break; sleep 0.25; done
check "-settings creates the file and opens Notepad" bash -c "test -f '$CFG' && pgrep -f notepad.exe >/dev/null"
check "the new file sets nothing (every line commented out)" bash -c "! grep -q '^[A-Za-z]' '$CFG'"
pkill -f 'notepad.exe'; wait
printf '[replacements]\r\nCreatorTool = "darkroom"\r\n' >"$CFG"
cp "$WORK/original.jpg" "$D/repl.jpg"
"$WINE" "$INST/tidy-exif.exe" "$(winpath "$D/repl.jpg")" &
wait_box; press Return # Yes
check "result reported" wait_box
press Return; wait
check "the settings' CreatorTool is written" test "$(exiftool -s3 -XMP-xmp:CreatorTool "$D/repl.jpg")" = darkroom
check "…and the other fields emptied" test -z "$(exiftool -s3 -XMP-xmpMM:DocumentID -XMP-xmpMM:InstanceID "$D/repl.jpg" | tr -d '[:space:]')"
"$WINE" "$INST/tidy-exif.exe" "$(winpath "$D/repl.jpg")" &
wait_box; press Return; sleep 2 # one box: "nothing to do". A question would be
# answered Yes by Return and then bring a second box (the result).
check "right-clicked again: nothing to do (the replacement isn't vendor metadata)" test "$(boxes)" -eq 0
while [ "$(boxes)" -ge 1 ]; do press Return; done; wait
check "…and the file is left alone" test "$(exiftool -s3 -XMP-xmp:CreatorTool "$D/repl.jpg")" = darkroom
check "…length preserved" test "$(stat -c %s "$WORK/original.jpg")" -eq "$(stat -c %s "$D/repl.jpg")"
printf '[replacements]\r\nCreatorTol = "typo"\r\n' >"$CFG"
cp "$WORK/original.jpg" "$D/bad.jpg"
"$WINE" "$INST/tidy-exif.exe" "$(winpath "$D/bad.jpg")" &
check "a misspelt key is reported" wait_box
press Return; wait
check "…and nothing is written" cmp -s "$WORK/original.jpg" "$D/bad.jpg"
rm -f "$D/repl.jpg" "$D/bad.jpg"
printf '[replacements]\r\n' >"$CFG"

say "-uninstall"
"$WINE" "$INST/tidy-exif.exe" -uninstall &
wait_box && press Return; wait
sleep 6; "$WINESERVER" -w # RemoveSelf deletes the folder after a short wait
check "verbs removed" bash -c "! '$WINE' reg query '$CLASSES\\SystemFileAssociations\\.jpg\\shell\\tidy-exif' >/dev/null 2>&1 && ! '$WINE' reg query '$CLASSES\\Directory\\Background\\shell\\tidy-exif' >/dev/null 2>&1"
check "Settings → Apps entry removed" bash -c "! '$WINE' reg query '$ARP' >/dev/null 2>&1"
check "Send To entry removed" test ! -e "$SENDTO/tidy-exif (remove vendor metadata).lnk"
check "install folder removed" test ! -d "$INST"
check "settings file kept" test -f "$CFG"

printf '\n%d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
