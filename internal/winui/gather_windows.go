// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:build windows

package winui

import (
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// One batch per right-click. Explorer starts the exe once per selected file
// (up to 15), all at nearly the same moment, so "is a collector running?" can't
// be answered by looking for one: none exists yet when the second process asks.
// A named mutex settles who is first (kmd-exif's approach): its creator opens a
// hidden message-only window and collects; everyone else finds that window and
// hands it their paths.
//
// The collector stops accepting (and destroys its window) before it releases
// the mutex, so a launch arriving after the batch closed is refused, retries,
// and becomes the collector of a batch of its own — never lost, never cleaned
// twice.

const (
	mutexName = `Local\tidy-exif.collect`
	className = "tidyexifCollector"
)

var (
	classNamePtr = utf16Ptr(className)
	classDone    bool

	// The collector's state, touched only on its (locked) thread.
	col struct {
		paths       []string
		start, last time.Time
		open        bool
	}
)

// Gather returns the batch this process should work on: its own paths plus
// those of every launch that joined it. handed is true when another process
// took the paths instead — then this one should just exit.
func Gather(paths []string) (batch []string, handed bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	deadline := time.Now().Add(10 * time.Second)
	for {
		h, err := windows.CreateMutex(nil, false, utf16Ptr(mutexName))
		if err == nil {
			defer windows.CloseHandle(h) // after collect has closed the window
			return collect(paths), false
		}
		if h != 0 {
			windows.CloseHandle(h)
		}
		if err != windows.ERROR_ALREADY_EXISTS || time.Now().After(deadline) {
			return paths, false // can't tell: a second batch beats a lost launch
		}
		if w := findCollector(); w != 0 && hand(w, paths) {
			return nil, true
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func findCollector() uintptr {
	w, _, _ := procFindWindowExW.Call(hwndMessage, 0, uintptr(unsafe.Pointer(classNamePtr)), 0)
	return w
}

// hand sends the paths to the collector; false if it refused them (its batch
// has closed) or didn't answer.
func hand(w uintptr, paths []string) bool {
	u := encodePaths(paths)
	if len(u) == 0 {
		return true // nothing to add
	}
	cds := copyDataStruct{dwData: copyDataMagic, cbData: uint32(len(u) * 2), lpData: uintptr(unsafe.Pointer(&u[0]))}
	var result uintptr
	ok, _, _ := procSendMessageTimeout.Call(w, wmCopyData, 0, uintptr(unsafe.Pointer(&cds)),
		smtoAbortIfHung, 5000, uintptr(unsafe.Pointer(&result)))
	runtime.KeepAlive(u)
	runtime.KeepAlive(&cds)
	return ok != 0 && result == 1
}

// collect runs the collector's message loop until the batch closes.
func collect(paths []string) []string {
	now := time.Now()
	col.paths = append([]string(nil), paths...)
	col.start, col.last, col.open = now, now, true

	hinst, _, _ := procGetModuleHandleW.Call(0)
	if !classDone {
		wc := wndClassExW{
			lpfnWndProc:   windows.NewCallback(wndProc),
			hInstance:     windows.Handle(hinst),
			lpszClassName: classNamePtr,
		}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		if r, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			return col.paths
		}
		classDone = true
	}
	hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(classNamePtr)), 0, 0,
		0, 0, 0, 0, hwndMessage, 0, hinst, 0)
	if hwnd == 0 {
		return col.paths
	}
	procSetTimer.Call(hwnd, 1, 50, 0)
	var m msgW
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return col.paths
}

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCopyData:
		if !col.open {
			return 0
		}
		ps := receivedPaths(lParam)
		if ps == nil {
			return 0
		}
		col.paths = append(col.paths, ps...)
		col.last = time.Now()
		return 1
	case wmTimer:
		if col.open && batchDone(col.start, col.last, time.Now()) {
			col.open = false
			procKillTimer.Call(hwnd, 1)
			procDestroyWindow.Call(hwnd)
		}
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

// receivedPaths decodes a WM_COPYDATA from hand; nil if it isn't ours.
func receivedPaths(lParam uintptr) []string {
	var cds copyDataStruct
	copyFrom(unsafe.Pointer(&cds), lParam, unsafe.Sizeof(cds))
	if cds.dwData != copyDataMagic || cds.cbData == 0 || cds.cbData%2 != 0 || cds.cbData > 1<<24 {
		return nil
	}
	u := make([]uint16, cds.cbData/2)
	copyFrom(unsafe.Pointer(&u[0]), cds.lpData, uintptr(cds.cbData))
	return decodePaths(u)
}
