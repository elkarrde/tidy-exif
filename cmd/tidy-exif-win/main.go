// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Command tidy-exif-win is tidy-exif's Windows right-click app, installed as
// tidy-exif.exe; the console CLI is tidy-exif-cli.exe. Same engine, no console
// window, results in message boxes. Build it with -H=windowsgui
// (make build-windows).
//
// It is also its own installer: released as tidy-exif-setup-<v>.exe, a bare
// launch under a name with "setup" in it installs (setup.IsSetupName) and the
// installed copy is always tidy-exif.exe.
//
//	tidy-exif-setup-<v>.exe          install (or update) for this user
//	tidy-exif.exe                    ask for a folder (offers to install first)
//	tidy-exif.exe <file|folder>…     tidy these JPEGs / the JPEGs in these folders
//	tidy-exif.exe -settings          edit %APPDATA%\tidy-exif\tidy-exif.toml
//	tidy-exif.exe -install           install for this user, add the menus
//	tidy-exif.exe -uninstall         remove all of it
//
// Explorer starts it once per selected file; the launches gather into one
// batch (winui.Gather), which is checked, confirmed once, then cleaned.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/elkarrde/tidy-exif/internal/setup"
	"github.com/elkarrde/tidy-exif/internal/shellmenu"
	"github.com/elkarrde/tidy-exif/internal/tidy"
	"github.com/elkarrde/tidy-exif/internal/winui"
)

func main() {
	args := os.Args[1:]
	if len(args) == 1 && looksLikeFlag(args[0]) {
		os.Exit(runFlag(strings.ToLower(strings.TrimLeft(args[0], "-/"))))
	}

	paths := make([]string, 0, len(args))
	for _, a := range args {
		if abs, err := filepath.Abs(a); err == nil {
			a = abs
		}
		paths = append(paths, a)
	}

	if len(paths) == 0 {
		// The setup file: install, or update an existing install.
		if self, err := os.Executable(); err == nil && setup.IsSetupName(self) {
			os.Exit(runSetup())
		}
		// A bare double-click on an exe that isn't installed: offer to install,
		// since the right-click entries are most of the point.
		if !shellmenu.Registered() && winui.Confirm(installOffer) {
			os.Exit(doInstall())
		}
		dir, err := winui.PickFolder()
		if err != nil {
			winui.ShowError(err.Error())
			os.Exit(1)
		}
		if dir == "" {
			return // cancelled
		}
		paths = []string{dir}
	}

	batch, handed := winui.Gather(paths)
	if handed {
		return
	}
	os.Exit(tidyUp(batch))
}

// tidyUp checks the batch, asks once, cleans, and reports.
func tidyUp(paths []string) int {
	// The settings first: a file that can't be trusted stops everything, so
	// nothing is emptied that was meant to be replaced.
	cfg, cfgPath, cfgFound, unknown, err := tidy.LoadUserConfig()
	if err != nil || len(unknown) > 0 {
		winui.ShowError(settingsErrorText(cfgPath, err, unknown))
		return 1
	}
	s := settings{path: cfgPath, found: cfgFound, replacements: cfg.Replacements}

	files, problems := tidy.Collect(paths)
	var found []finding
	for _, f := range files {
		_, report, err := tidy.Inspect(f)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", filepath.Base(f), err))
			continue
		}
		if tidy.NeedsClean(report, cfg.Replacements) {
			found = append(found, finding{path: f, what: tidy.Summary(report)})
		}
	}
	if len(found) == 0 {
		msg := nothingText(len(files), problems)
		if len(problems) > 0 {
			winui.Warn(msg)
			return 1
		}
		winui.Info(msg)
		return 0
	}
	if !winui.Confirm(confirmText(found, len(files), s)) {
		return 0
	}
	var cleaned int
	for _, f := range found {
		// The settings' replacement values, every other target field emptied,
		// and no .bak: the edits are length-preserving and touch only the
		// software-identifier fields, and the question above was the chance
		// to say no.
		// Read again rather than keep every file in memory while the question
		// is open; that also cleans what is on disk now.
		data, report, err := tidy.Inspect(f.path)
		if err == nil && !tidy.NeedsClean(report, cfg.Replacements) {
			continue // cleaned meanwhile (another batch)
		}
		if err == nil {
			err = tidy.Clean(f.path, data, cfg.Replacements, false)
		}
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", filepath.Base(f.path), err))
			continue
		}
		cleaned++
	}
	msg := doneText(cleaned, problems)
	if len(problems) > 0 {
		winui.Warn(msg)
		return 1
	}
	winui.Info(msg)
	return 0
}

// runSetup is the setup file's whole job: ask, then install. Already
// installed, the same install updates it in place.
func runSetup() int {
	q := installOffer
	if shellmenu.Registered() {
		q = updateOffer
	}
	if !winui.Confirm(q) {
		return 0
	}
	return doInstall()
}

const updateOffer = `tidy-exif is already installed for this user.

Install version ` + tidy.Version + ` over it? The right-click menu, Start-menu and Send To entries stay as they are.`

const installOffer = `Install tidy-exif ` + tidy.Version + ` for this user?

It adds "` + shellmenu.Label + `" to the right-click menu of JPEG files and of folders, a Start-menu entry and a Send To entry.

No administrator rights are needed; remove it any time from Settings > Apps > Installed apps.`

func runFlag(flag string) int {
	switch flag {
	case "install":
		return doInstall()
	case "uninstall":
		return doUninstall(false)
	case "uninstall-quiet":
		return doUninstall(true)
	case "settings":
		return openSettings()
	case "version":
		winui.Info("tidy-exif " + tidy.Version + "\n\nFree software (MPL-2.0): https://github.com/elkarrde/tidy-exif")
		return 0
	default:
		winui.Info(help)
		if flag == "help" || flag == "h" || flag == "?" {
			return 0
		}
		return 2
	}
}

const help = `tidy-exif — remove vendor metadata (editing-software signatures) from JPEGs

  tidy-exif.exe                  choose a folder to tidy
  tidy-exif.exe <files|folders>  tidy these JPEGs
  tidy-exif.exe -settings        edit the replacement values (tidy-exif.toml)
  tidy-exif.exe -install         install for this user (menus, Start, Send To)
  tidy-exif.exe -uninstall       remove it again
  tidy-exif.exe -version         show the version

Settings live in %APPDATA%\tidy-exif\tidy-exif.toml (no file: every field
is emptied). The command line reads only the file its --config names.

For the command line (check, clean, --dry-run, --backup, --config) use
tidy-exif-cli.exe, from the tidy-exif-<version>-windows-amd64.zip download.`

// openSettings creates the settings file from the template if it is missing
// (every line commented out, so that alone changes nothing) and opens it in
// Notepad. The file is the user's: updates and uninstalling leave it alone.
func openSettings() int {
	path, err := tidy.EnsureUserConfig()
	if err == nil {
		err = winui.OpenInNotepad(path)
	}
	if err != nil {
		winui.ShowError(err.Error())
		return 1
	}
	return 0
}

// doInstall copies the app into place first, then points every registration
// at that copy rather than at the download the user is about to delete.
func doInstall() int {
	exe, err := setup.Install(tidy.Version)
	if err != nil {
		winui.ShowError(err.Error())
		return 1
	}
	if err := shellmenu.InstallAt(exe); err != nil {
		winui.ShowError(err.Error())
		return 1
	}
	winui.Info(fmt.Sprintf(`tidy-exif %s is installed.

Right-click a folder, or up to 15 JPEG files, and choose "%s".
For more files at once: Send to > tidy-exif.
On Windows 11 the entry is under "Show more options".

Installed to:
%s

Replacement values instead of empty fields: Start menu > tidy-exif settings.

To remove it: Settings > Apps > Installed apps > tidy-exif.

tidy-exif is free software (MPL-2.0); source and licence:
`+setup.URL+`
https://github.com/elkarrde/tidy-exif`, tidy.Version, shellmenu.Label, filepath.Dir(exe)))
	return 0
}

// doUninstall removes the menus and the app; both halves are tried whatever
// the other does, since a menu entry pointing at a deleted exe is the worst
// leftover. RemoveSelf goes last: it deletes the running exe after exit.
func doUninstall(quiet bool) int {
	var failures []string
	if err := shellmenu.Uninstall(); err != nil {
		failures = append(failures, err.Error())
	}
	if err := setup.Uninstall(); err != nil {
		failures = append(failures, err.Error())
	}
	code := 0
	if len(failures) > 0 {
		code = 1
		if !quiet {
			winui.ShowError(errors.New(strings.Join(failures, "\n")).Error())
		}
	} else if !quiet {
		msg := "tidy-exif has been removed."
		if p, err := tidy.UserConfigPath(); err == nil {
			if _, err := os.Stat(p); err == nil {
				msg += "\n\nYour settings file was kept, for a later install:\n" + p
			}
		}
		winui.Info(msg)
	}
	if err := setup.RemoveSelf(); err != nil && !quiet {
		winui.ShowError(err.Error())
		code = 1
	}
	return code
}

// looksLikeFlag: "-install", "--install", "/install" — but not a path like
// "/home/x/a.jpg".
func looksLikeFlag(s string) bool {
	if strings.HasPrefix(s, "-") {
		return true
	}
	return strings.HasPrefix(s, "/") && strings.Count(s, "/") == 1 && !strings.Contains(s, ".")
}
