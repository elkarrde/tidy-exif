// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package main

// The message-box texts, kept free of Win32 so they test on every platform.

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/elkarrde/tidy-exif/internal/tidy"
)

// finding is a JPEG that carries vendor metadata, and what wrote it.
type finding struct {
	path string
	what string
}

// listMax is how many names a message box lists before "… and N more".
const listMax = 12

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// settings is what the settings file (tidy.UserConfigPath) said: found is
// false when there is none, and every field is then emptied.
type settings struct {
	path         string
	found        bool
	replacements map[string]string
}

// confirmText asks before writing: which files, and what will happen.
func confirmText(found []finding, total int, s settings) string {
	var b strings.Builder
	if len(found) == total {
		fmt.Fprintf(&b, "Remove the vendor metadata from %s?\n\n", plural(total, "JPEG", "JPEGs"))
	} else {
		fmt.Fprintf(&b, "Remove the vendor metadata from %d of %s?\n(The others have none.)\n\n", len(found), plural(total, "JPEG", "JPEGs"))
	}
	for i, f := range found {
		if i == listMax {
			fmt.Fprintf(&b, "  … and %d more\n", len(found)-listMax)
			break
		}
		fmt.Fprintf(&b, "  %s — %s\n", filepath.Base(f.path), short(f.what, 40))
	}
	var set []string
	for _, f := range tidy.Fields {
		if v := s.replacements[f]; v != "" {
			set = append(set, fmt.Sprintf("  %s = %q", f, short(v, 40)))
		}
	}
	if len(set) == 0 {
		b.WriteString("\nThe editing-software names, edit history and document IDs are emptied in place; " +
			"the picture and all other metadata stay as they are. No backup copy is made.")
	} else {
		b.WriteString("\nReplacement values from your settings (" + s.path + "):\n" + strings.Join(set, "\n") +
			"\nEvery other editing-software name, edit history and document ID is emptied in place; " +
			"the picture and all other metadata stay as they are. No backup copy is made.")
	}
	return b.String()
}

// settingsErrorText stops a run whose settings file can't be trusted: better
// nothing written than fields emptied that were meant to be replaced.
func settingsErrorText(path string, err error, unknown []string) string {
	var why string
	if err != nil {
		why = err.Error()
	} else {
		why = "Unknown settings: " + strings.Join(unknown, ", ") +
			"\nField names go under [replacements], spelt as in the template."
	}
	return "Nothing was changed: the settings file has a problem.\n\n" + path + "\n\n" + why +
		"\n\nFix it from the Start menu (tidy-exif settings), or delete the file to empty every field again."
}

// nothingText reports a batch with nothing to clean.
func nothingText(total int, problems []string) string {
	var msg string
	switch total {
	case 0:
		msg = "No JPEG files were selected."
	case 1:
		msg = "This JPEG has no vendor metadata — nothing to do."
	default:
		msg = fmt.Sprintf("None of the %d JPEGs has vendor metadata — nothing to do.", total)
	}
	return msg + problemText(problems)
}

// doneText reports the outcome after writing.
func doneText(cleaned int, problems []string) string {
	return "Removed the vendor metadata from " + plural(cleaned, "JPEG", "JPEGs") + "." + problemText(problems)
}

func problemText(problems []string) string {
	if len(problems) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n\n%s could not be read or written:\n", plural(len(problems), "file", "files"))
	for i, p := range problems {
		if i == listMax {
			fmt.Fprintf(&b, "  … and %d more\n", len(problems)-listMax)
			break
		}
		b.WriteString("  " + p + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func short(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
