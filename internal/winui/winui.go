// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package winui is the little Win32 the right-click app needs: message boxes,
// the shell's folder picker, and Gather, which turns Explorer's one launch per
// selected file back into one batch. Pure Win32 through golang.org/x/sys/windows
// (no cgo), so the app stays one self-contained .exe.
//
// Adapted from kmd-exif's winui (its dialogs and single-instance hand-off, built
// on contextexif's Win32 approach, verified on real Windows). kmd-exif forwards
// paths to its open main window; tidy-exif has no main window, so the first
// launch opens a hidden message-only window that collects the others' paths
// until they stop arriving.
package winui

import (
	"strings"
	"time"
	"unicode/utf16"
)

// How long the first launch waits for the others: until Quiet has passed with
// no new path, but never longer than Max. Explorer starts all of a selection's
// launches at nearly the same moment, so Quiet only has to cover process start.
const (
	Quiet = 600 * time.Millisecond
	Max   = 8 * time.Second
)

// copyDataMagic marks a WM_COPYDATA as ours ("TIDY").
const copyDataMagic = 0x54494459

// encodePaths packs paths for WM_COPYDATA: UTF-16, NUL-separated.
func encodePaths(paths []string) []uint16 {
	return utf16.Encode([]rune(strings.Join(paths, "\x00")))
}

// decodePaths is encodePaths' inverse; empty entries are dropped.
func decodePaths(u []uint16) []string {
	var out []string
	for _, p := range strings.Split(string(utf16.Decode(u)), "\x00") {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// batchDone reports whether the collector should stop waiting: Quiet has
// passed since the last arrival, or Max since it started.
func batchDone(start, last, now time.Time) bool {
	return now.Sub(last) >= Quiet || now.Sub(start) >= Max
}
