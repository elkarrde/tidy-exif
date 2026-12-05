// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package winui

import (
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// OpenInNotepad opens path in Notepad and returns at once. Notepad, named by
// its full path, rather than the file's association: a .toml has none on a
// fresh Windows, which would bring up "How do you want to open this file?".
// Notepad is a GUI program, so no console window appears.
func OpenInNotepad(path string) error {
	notepad := "notepad.exe"
	if sys, err := windows.GetSystemDirectory(); err == nil {
		notepad = filepath.Join(sys, "notepad.exe")
	}
	cmd := exec.Command(notepad, path)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
