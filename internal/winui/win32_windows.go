// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:build windows

package winui

// The Win32 entry points, constants and structs the package uses — a subset of
// kmd-exif's win32_windows.go, with the same names.

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	ole32    = windows.NewLazySystemDLL("ole32.dll")

	procRegisterClassExW   = user32.NewProc("RegisterClassExW")
	procCreateWindowExW    = user32.NewProc("CreateWindowExW")
	procDefWindowProcW     = user32.NewProc("DefWindowProcW")
	procDestroyWindow      = user32.NewProc("DestroyWindow")
	procPostQuitMessage    = user32.NewProc("PostQuitMessage")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procTranslateMessage   = user32.NewProc("TranslateMessage")
	procDispatchMessageW   = user32.NewProc("DispatchMessageW")
	procSendMessageTimeout = user32.NewProc("SendMessageTimeoutW")
	procFindWindowExW      = user32.NewProc("FindWindowExW")
	procSetTimer           = user32.NewProc("SetTimer")
	procKillTimer          = user32.NewProc("KillTimer")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")

	procSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")

	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")
)

const (
	wmDestroy  = 0x0002
	wmCopyData = 0x004A
	wmTimer    = 0x0113

	// hwndMessage is the parent of message-only windows: invisible, never
	// enumerated, but reachable with FindWindowEx and SendMessage.
	hwndMessage = ^uintptr(2) // (HWND)-3

	smtoAbortIfHung = 0x0002

	mbOK            = 0x0000
	mbYesNo         = 0x0004
	mbIconError     = 0x0010
	mbIconQuestion  = 0x0020
	mbIconWarning   = 0x0030
	mbIconInfo      = 0x0040
	mbSetForeground = 0x00010000
	idYes           = 6
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     windows.Handle
	hIcon         windows.Handle
	hCursor       windows.Handle
	hbrBackground windows.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       windows.Handle
}

type point struct{ x, y int32 }

type msgW struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
	private uint32
}

type copyDataStruct struct {
	dwData uintptr
	cbData uint32
	lpData uintptr
}

// copyFrom copies a struct the system handed us by address into dst.
func copyFrom(dst unsafe.Pointer, src uintptr, size uintptr) {
	procRtlMoveMemory.Call(uintptr(dst), src, size)
}

func utf16Ptr(s string) *uint16 {
	p, err := windows.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	if err != nil {
		p, _ = windows.UTF16PtrFromString("")
	}
	return p
}

func messageBoxResult(text, caption string, flags uint32) int32 {
	id, err := windows.MessageBox(0, utf16Ptr(text), utf16Ptr(caption), flags|mbSetForeground)
	if err != nil {
		return 0
	}
	return id
}
