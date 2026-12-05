// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package shellmenu registers tidy-exif's Explorer context-menu entries, all
// per-user under HKCU\Software\Classes (no admin):
//
//   - on .jpg/.jpeg files (SystemFileAssociations, so no other type gets it):
//     "<exe>" "%1". Explorer launches the exe once per selected file
//     (MultiSelectModel=Document does not batch; contextexif found that on real
//     Windows) and hides the verb past 15 files; the app collects the launches
//     into one run (internal/winui), and Send To covers bigger selections.
//   - on folders (Directory) and on a folder's empty space
//     (Directory\Background, whose placeholder is %V): the JPEGs in that folder.
//
// Adapted from kmd-exif's shellmenu, itself from contextexif's (verified on
// real Windows) — keep it close to them. The planned shared "EXIF…" cascade
// (FUTURE.md) would replace the top-level verb with a child of that menu.
package shellmenu

import (
	"errors"

	"github.com/elkarrde/tidy-exif/internal/tidy"
)

// Verb is the registry verb name; Label the menu text.
const (
	Verb  = "tidy-exif"
	Label = "Remove vendor metadata (tidy-exif)"
)

// Extensions are the file types the file verb is registered on.
var Extensions = tidy.Extensions

// ErrUnsupported is returned off Windows.
var ErrUnsupported = errors.New("context-menu registration is only implemented on Windows")

const classes = `Software\Classes`

// verbKey is one place the verb is registered: its key below HKCU, and the
// placeholder Explorer substitutes the clicked item for.
type verbKey struct {
	path        string
	placeholder string
}

// verbKeys lists every registration, files first.
func verbKeys() []verbKey {
	var out []verbKey
	for _, ext := range Extensions {
		out = append(out, verbKey{classes + `\SystemFileAssociations\` + ext + `\shell\` + Verb, "%1"})
	}
	return append(out,
		verbKey{classes + `\Directory\shell\` + Verb, "%1"},
		verbKey{classes + `\Directory\Background\shell\` + Verb, "%V"},
	)
}

func (k verbKey) command() string { return k.path + `\command` }

// commandValue is the launch command: the quoted exe and the quoted
// placeholder, so paths with spaces survive.
func commandValue(exe, placeholder string) string {
	return `"` + exe + `" "` + placeholder + `"`
}

func iconValue(exe string) string { return exe + ",0" }
