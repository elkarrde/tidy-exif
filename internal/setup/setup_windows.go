// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:build windows

package setup

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// InstallDir is %LOCALAPPDATA%\Programs\tidy-exif.
func InstallDir() (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil || base == "" {
		base = os.Getenv("LOCALAPPDATA")
	}
	if base == "" {
		return "", fmt.Errorf("setup: cannot locate the local application data folder")
	}
	return filepath.Join(append([]string{base}, programsSubdir...)...), nil
}

// startMenuDir is the Start-menu folder holding the shortcuts.
func startMenuDir() (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
	if err != nil || base == "" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("setup: cannot locate the Start menu folder")
		}
		base = filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs")
	}
	return filepath.Join(append([]string{base}, startMenuSubdir...)...), nil
}

// sendToDir is the user's Send To folder.
func sendToDir() (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_SendTo, 0)
	if err != nil || base == "" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("setup: cannot locate the Send To folder")
		}
		base = filepath.Join(appData, "Microsoft", "Windows", "SendTo")
	}
	return base, nil
}

// Install copies the running executable to InstallDir, writes the uninstall
// entry and the shortcuts, and returns the installed path — the one every
// registration must point at. Re-running it upgrades in place.
func Install(version string) (string, error) {
	src, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("setup: cannot locate executable: %w", err)
	}
	dir, err := InstallDir()
	if err != nil {
		return "", err
	}
	exe := filepath.Join(dir, ExeName)
	if err := copyExe(src, exe); err != nil {
		return "", err
	}
	for _, n := range legacyExeNames { // best effort: a running old copy stays
		_ = os.Remove(filepath.Join(dir, n))
		_ = os.Remove(filepath.Join(dir, n+".old"))
	}
	if err := writeUninstallEntry(exe, dir, version); err != nil {
		return "", err
	}
	if err := writeShortcuts(exe); err != nil {
		return "", err
	}
	return exe, nil
}

// copyExe places the running binary at dst. A running .exe can't be
// overwritten but can be renamed, so the old copy is moved aside first: an
// upgrade works while the previous version is open.
func copyExe(src, dst string) error {
	if samePath(src, dst) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("setup: create %s: %w", filepath.Dir(dst), err)
	}
	old := dst + ".old"
	_ = os.Remove(old)
	if _, err := os.Stat(dst); err == nil {
		if err := os.Rename(dst, old); err != nil {
			return fmt.Errorf("setup: replace %s: %w", dst, err)
		}
	}
	if err := copyFile(src, dst); err != nil {
		if _, statErr := os.Stat(old); statErr == nil {
			_ = os.Rename(old, dst)
		}
		return err
	}
	_ = os.Remove(old)
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("setup: read %s: %w", src, err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("setup: write %s: %w", dst, err)
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return fmt.Errorf("setup: write %s: %w", dst, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("setup: write %s: %w", dst, err)
	}
	return nil
}

func samePath(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }

func writeUninstallEntry(exe, dir, version string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, arpKeyPath(), registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("setup: create %s: %w", arpKeyPath(), err)
	}
	defer k.Close()
	var size int64
	if fi, err := os.Stat(exe); err == nil {
		size = fi.Size()
	}
	now := time.Now()
	for name, value := range arpValues(exe, dir, version, installDate(now.Year(), int(now.Month()), now.Day())) {
		if err := k.SetStringValue(name, value); err != nil {
			return fmt.Errorf("setup: set %s\\%q: %w", arpKeyPath(), name, err)
		}
	}
	for name, value := range arpDWords(sizeKB(size)) {
		if err := k.SetDWordValue(name, value); err != nil {
			return fmt.Errorf("setup: set %s\\%q: %w", arpKeyPath(), name, err)
		}
	}
	return nil
}

// writeShortcuts creates the Start-menu folder (the app, which asks for a
// folder to tidy, and its uninstaller) and the Send To entry.
func writeShortcuts(exe string) error {
	dir, err := startMenuDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("setup: create %s: %w", dir, err)
	}
	shortcuts := []shortcut{
		{path: filepath.Join(dir, appShortcutName()), target: exe,
			description: "Remove vendor metadata from the JPEGs in a folder", icon: exe},
		{path: filepath.Join(dir, settingsShortcutName()), target: exe, args: "-settings",
			description: "Replacement values instead of empty fields (tidy-exif.toml)", icon: exe},
		{path: filepath.Join(dir, uninstallShortcutName()), target: exe, args: "-uninstall",
			description: "Remove " + AppName + " from this computer", icon: exe},
	}
	if send, err := sendToDir(); err == nil {
		removeLegacySendTo(send)
		shortcuts = append(shortcuts, shortcut{path: filepath.Join(send, sendToShortcutName()), target: exe,
			description: "Remove vendor metadata from the selected JPEGs", icon: exe})
	}
	for _, s := range shortcuts {
		if err := s.write(); err != nil {
			return err
		}
	}
	return nil
}

// Uninstall undoes Install: the uninstall entry, the shortcuts and — unless it
// is running from it — the installed copy (RemoveSelf finishes that).
func Uninstall() error {
	if err := registry.DeleteKey(registry.CURRENT_USER, arpKeyPath()); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("setup: delete %s: %w", arpKeyPath(), err)
	}
	if dir, err := startMenuDir(); err == nil {
		if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("setup: remove %s: %w", dir, err)
		}
	}
	if send, err := sendToDir(); err == nil {
		if err := os.Remove(filepath.Join(send, sendToShortcutName())); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("setup: remove the Send To entry: %w", err)
		}
		removeLegacySendTo(send)
	}
	dir, err := InstallDir()
	if err != nil {
		return err
	}
	if runningFrom(dir) {
		return nil
	}
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("setup: remove %s: %w", dir, err)
	}
	return nil
}

// RemoveSelf deletes the install directory when the running exe is inside it,
// through a detached cmd.exe that waits for this process to exit. Call it last.
func RemoveSelf() error {
	dir, err := InstallDir()
	if err != nil {
		return err
	}
	if !runningFrom(dir) {
		return nil
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil
	}
	// ping is the wait (timeout reads the keyboard, which a hidden console
	// can't offer).
	//
	// CREATE_NO_WINDOW alone, never with DETACHED_PROCESS: Windows ignores
	// CREATE_NO_WINDOW when DETACHED_PROCESS is set, so cmd.exe then has no
	// console and ping.exe, a console program, gets a new *visible* one — the
	// "Pinging 127.0.0.1" window seen on Windows 11 (2026-12-05). With
	// CREATE_NO_WINDOW cmd.exe gets a hidden console, which ping inherits.
	// The process still outlives us: Release only drops our handle.
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CmdLine:       `cmd.exe /c ping -n 5 127.0.0.1 >nul & rd /s /q "` + dir + `"`,
		CreationFlags: windows.CREATE_NO_WINDOW,
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("setup: schedule removal of %s: %w", dir, err)
	}
	return cmd.Process.Release()
}

// removeLegacySendTo deletes Send To entries under names earlier builds used.
func removeLegacySendTo(dir string) {
	for _, n := range legacySendToNames {
		_ = os.Remove(filepath.Join(dir, n))
	}
}

func runningFrom(dir string) bool {
	self, err := os.Executable()
	if err != nil {
		return false
	}
	return samePath(filepath.Dir(self), dir)
}
