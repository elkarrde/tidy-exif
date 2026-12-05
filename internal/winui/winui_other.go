// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:build !windows

package winui

import (
	"errors"
	"fmt"
	"os"
)

// Gather has no other launches to wait for off Windows.
func Gather(paths []string) ([]string, bool) { return paths, false }

// PickFolder is Windows-only.
func PickFolder() (string, error) {
	return "", errors.New("the folder picker is Windows-only; use the tidy-exif command")
}

// OpenInNotepad is Windows-only.
func OpenInNotepad(string) error { return errors.New("Notepad is Windows-only") }

// ShowError prints to stderr off Windows.
func ShowError(msg string) { fmt.Fprintln(os.Stderr, msg) }

// Info prints to stdout off Windows.
func Info(msg string) { fmt.Println(msg) }

// Warn prints to stderr off Windows.
func Warn(msg string) { fmt.Fprintln(os.Stderr, msg) }

// Confirm answers no off Windows: there is no one to ask.
func Confirm(string) bool { return false }
