// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package setup makes tidy-exif an app Windows knows about: it copies the
// right-click app to %LOCALAPPDATA%\Programs\tidy-exif, lists it in Settings → Apps,
// and adds a Start-menu folder and a Send To entry. Everything is per-user
// (HKCU, %LOCALAPPDATA%, %APPDATA%), so there is no installer and no admin.
//
// Copied from kmd-exif's setup, itself adapted from contextexif's (verified on
// real Windows); only the names differ — keep it close to them. As there, the exported
// entry points dispatch to _windows.go / _other.go, and this file holds the
// platform-independent naming and registry values, unit-tested everywhere.
package setup

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// The app's identity: the name Settings → Apps shows, the Start-menu folder,
// the installed file name.
const (
	AppName   = "tidy-exif"
	Publisher = "iso3200.net" // as contextexif and kmd-exif
	ExeName   = "tidy-exif.exe"
	URL       = "https://iso3200.org/tidy-exif/"
)

// legacyExeNames are installed file names earlier builds used; Install removes
// them, so an upgrade leaves one exe behind, not two.
var legacyExeNames = []string{"tidy-exifw.exe"}

// setupWord finds "setup" as a word of its own in a file name: bounded by the
// start or end, or by - _ . space or "(" — so "tidy-exif-setup", "tidy-exif-
// setup-0.2.0", "tidy-exif-0.2.0-setup" and a browser's "tidy-exif-setup (1)"
// all match, and "tidy-exifsetup" or "setupper" don't.
var setupWord = regexp.MustCompile(`(^|[-_. ])setup($|[-_. (])`)

// IsSetupName reports whether an executable's own file name marks it as the
// installer (tidy-exif-setup-0.2.0.exe): run bare, it installs rather than
// asking for a folder. The installed copy is always ExeName, so it is never one.
// A damaged name only loses the shortcut: the app run bare still offers to
// install when it isn't installed.
func IsSetupName(path string) bool {
	base := path
	if i := strings.LastIndexAny(base, `\/`); i >= 0 { // either separator, any OS
		base = base[i+1:]
	}
	base = strings.TrimSuffix(strings.ToLower(base), ".exe")
	return setupWord.MatchString(base)
}

// uninstallRoot is the per-user "Add or remove programs" list, below HKCU.
const uninstallRoot = `Software\Microsoft\Windows\CurrentVersion\Uninstall`

func arpKeyPath() string { return uninstallRoot + `\` + AppName }

// programsSubdir is below %LOCALAPPDATA%; startMenuSubdir below the Start
// menu's Programs folder.
var (
	programsSubdir  = []string{"Programs", AppName}
	startMenuSubdir = []string{AppName}
)

func appShortcutName() string       { return AppName + ".lnk" }
func uninstallShortcutName() string { return "Uninstall " + AppName + ".lnk" }

// settingsShortcutName opens the per-user settings file (-settings).
func settingsShortcutName() string { return AppName + " settings.lnk" }

// sendToShortcutName is the Send To entry: the one way to hand the app more
// than 15 files at once (Explorer hides a context-menu verb past 15), and all
// of them in one launch.
func sendToShortcutName() string { return AppName + " (remove vendor metadata).lnk" }

// legacySendToNames are Send To entries earlier builds wrote; install and
// uninstall remove them, so an upgrade doesn't leave two.
var legacySendToNames = []string{AppName + " (remove Adobe metadata).lnk"}

func uninstallCommand(exe string) string      { return `"` + exe + `" -uninstall` }
func quietUninstallCommand(exe string) string { return `"` + exe + `" -uninstall-quiet` }
func displayIcon(exe string) string           { return exe + ",0" }

// arpValues builds the uninstall entry's string values.
func arpValues(exe, dir, version, installDate string) map[string]string {
	return map[string]string{
		"DisplayName":          AppName,
		"DisplayVersion":       version,
		"Publisher":            Publisher,
		"DisplayIcon":          displayIcon(exe),
		"InstallLocation":      dir,
		"UninstallString":      uninstallCommand(exe),
		"QuietUninstallString": quietUninstallCommand(exe),
		"InstallDate":          installDate,
		"URLInfoAbout":         URL,
	}
}

// arpDWords are the entry's numeric values; EstimatedSize is in KB.
func arpDWords(sizeKB uint32) map[string]uint32 {
	return map[string]uint32{"EstimatedSize": sizeKB, "NoModify": 1, "NoRepair": 1}
}

func sizeKB(bytes int64) uint32 {
	if bytes <= 0 {
		return 0
	}
	return uint32((bytes + 1023) / 1024)
}

// installDate is the YYYYMMDD string the registry value expects.
func installDate(year, month, day int) string {
	return strconv.Itoa(year) + pad2(month) + pad2(day)
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// ErrUnsupported is returned off Windows.
var ErrUnsupported = errors.New("installing is only implemented on Windows")
