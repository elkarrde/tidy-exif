// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:build windows

package winui

import (
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const appName = "tidy-exif"

// ShowError shows a modal error box: under -H=windowsgui there is no console.
func ShowError(msg string) { messageBoxResult(msg, appName, mbIconError|mbOK) }

// Info shows a modal information box.
func Info(msg string) { messageBoxResult(msg, appName, mbIconInfo|mbOK) }

// Warn shows a modal warning box.
func Warn(msg string) { messageBoxResult(msg, appName, mbIconWarning|mbOK) }

// Confirm asks yes/no; anything but a deliberate Yes is no.
func Confirm(msg string) bool {
	return messageBoxResult(msg, appName, mbIconQuestion|mbYesNo) == idYes
}

// PickFolder shows the shell's folder dialog and returns the chosen folder, or
// "" when cancelled.
func PickFolder() (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err == nil {
		defer windows.CoUninitialize()
	}
	return pickFolder(0, "")
}

// The folder dialog is the shell's own (IFileOpenDialog with FOS_PICKFOLDERS):
// address bar, favourites and recent places, which the old SHBrowseForFolder
// tree lacks — and photographs live deep in folder trees. Copied from kmd-exif.

var (
	clsidFileOpenDialog = windows.GUID{Data1: 0xDC1C5A9C, Data2: 0xE88A, Data3: 0x4DDE,
		Data4: [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidFileOpenDialog = windows.GUID{Data1: 0xD57C7288, Data2: 0xD4AD, Data3: 0x4768,
		Data4: [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
	iidShellItem = windows.GUID{Data1: 0x43826D1E, Data2: 0xE718, Data3: 0x42EE,
		Data4: [8]byte{0xBC, 0x55, 0xA1, 0xE2, 0x61, 0xC3, 0x7B, 0xFE}}
)

const (
	fosPickFolders     = 0x00000020
	fosForceFileSystem = 0x00000040
	fosPathMustExist   = 0x00000800
	sigdnFileSysPath   = 0x80058000
)

type iUnknownVtbl struct{ QueryInterface, AddRef, Release uintptr }

// fileDialogVtbl is IFileOpenDialog up to GetResult, in declaration order
// (shobjidl_core.h): the order is the interface, so it is kept complete.
type fileDialogVtbl struct {
	iUnknownVtbl
	Show                uintptr
	SetFileTypes        uintptr
	SetFileTypeIndex    uintptr
	GetFileTypeIndex    uintptr
	Advise              uintptr
	Unadvise            uintptr
	SetOptions          uintptr
	GetOptions          uintptr
	SetDefaultFolder    uintptr
	SetFolder           uintptr
	GetFolder           uintptr
	GetCurrentSelection uintptr
	SetFileName         uintptr
	GetFileName         uintptr
	SetTitle            uintptr
	SetOkButtonLabel    uintptr
	SetFileNameLabel    uintptr
	GetResult           uintptr
}

type shellItemVtbl struct {
	iUnknownVtbl
	BindToHandler  uintptr
	GetParent      uintptr
	GetDisplayName uintptr
}

// comObject is a COM interface seen as its vtable pointer.
type comObject struct{ vtbl unsafe.Pointer }

func (o *comObject) release() {
	syscall.SyscallN((*iUnknownVtbl)(o.vtbl).Release, uintptr(unsafe.Pointer(o)))
}

// pickFolder shows the folder dialog starting at start and returns the chosen
// folder, or "" when cancelled. Runs on the UI thread, which is in an STA.
func pickFolder(owner windows.HWND, start string) (string, error) {
	var dlg *comObject
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidFileOpenDialog)), 0, windows.CLSCTX_INPROC_SERVER,
		uintptr(unsafe.Pointer(&iidFileOpenDialog)), uintptr(unsafe.Pointer(&dlg)))
	if hr != 0 || dlg == nil {
		return "", windows.Errno(hr)
	}
	defer dlg.release()
	v := (*fileDialogVtbl)(dlg.vtbl)
	this := uintptr(unsafe.Pointer(dlg))

	var opts uint32
	syscall.SyscallN(v.GetOptions, this, uintptr(unsafe.Pointer(&opts)))
	syscall.SyscallN(v.SetOptions, this, uintptr(opts|fosPickFolders|fosForceFileSystem|fosPathMustExist))
	title := utf16Ptr("Choose a folder of JPEGs to tidy — " + appName)
	syscall.SyscallN(v.SetTitle, this, uintptr(unsafe.Pointer(title)))

	if start != "" {
		var item *comObject
		p := utf16Ptr(start)
		if hr, _, _ := procSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(p)), 0,
			uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item))); hr == 0 && item != nil {
			syscall.SyscallN(v.SetFolder, this, uintptr(unsafe.Pointer(item)))
			item.release()
		}
		runtime.KeepAlive(p)
	}

	if hr, _, _ := syscall.SyscallN(v.Show, this, uintptr(owner)); hr != 0 {
		runtime.KeepAlive(title)
		return "", nil // cancelled (or nothing chosen): not an error
	}
	runtime.KeepAlive(title)

	var item *comObject
	if hr, _, _ := syscall.SyscallN(v.GetResult, this, uintptr(unsafe.Pointer(&item))); hr != 0 || item == nil {
		return "", windows.Errno(hr)
	}
	defer item.release()
	var name *uint16
	if hr, _, _ := syscall.SyscallN((*shellItemVtbl)(item.vtbl).GetDisplayName,
		uintptr(unsafe.Pointer(item)), sigdnFileSysPath, uintptr(unsafe.Pointer(&name))); hr != 0 || name == nil {
		return "", windows.Errno(hr)
	}
	path := windows.UTF16PtrToString(name)
	procCoTaskMemFree.Call(uintptr(unsafe.Pointer(name)))
	return path, nil
}
