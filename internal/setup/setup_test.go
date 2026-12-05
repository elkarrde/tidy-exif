// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package setup

import (
	"strings"
	"testing"
)

func TestUninstallEntry(t *testing.T) {
	if got := arpKeyPath(); got != `Software\Microsoft\Windows\CurrentVersion\Uninstall\tidy-exif` {
		t.Errorf("arpKeyPath %q", got)
	}
	const exe = `C:\Users\A B\AppData\Local\Programs\tidy-exif\tidy-exif.exe`
	v := arpValues(exe, `C:\Users\A B\AppData\Local\Programs\tidy-exif`, "0.6.0", "20261127")
	for _, name := range []string{"DisplayName", "UninstallString", "DisplayVersion"} {
		if v[name] == "" {
			t.Errorf("%s empty", name)
		}
	}
	// The path has a space: unquoted, cmd would see two arguments.
	for _, cmd := range []string{v["UninstallString"], v["QuietUninstallString"]} {
		if !strings.HasPrefix(cmd, `"`+exe+`" -`) {
			t.Errorf("unquoted command %q", cmd)
		}
	}
	if installDate(2026, 1, 5) != "20260105" || sizeKB(1) != 1 || sizeKB(0) != 0 {
		t.Error("installDate/sizeKB")
	}
}

func TestIsSetupName(t *testing.T) {
	for name, want := range map[string]bool{
		`C:\Users\a\Downloads\tidy-exif-setup-0.2.0.exe`: true,
		`tidy-exif-setup.exe`:                            true,
		`TIDY-EXIF-SETUP.EXE`:                            true,
		`tidy-exif-0.2.0-setup.exe`:                      true,
		`tidy-exif-setup (1).exe`:                        true,
		`tidy-exif_setup_0.2.0_windows-amd64.exe`:        true,
		`setup.exe`:                      true,
		`/tmp/tidy-exif-setup-0.2.0.exe`: true,
		`C:\setup\tidy-exif.exe`:         false, // the folder doesn't count
		`tidy-exif-0.2.0.exe`:            false,
		`tidy-exifsetup.exe`:             false,
		`tidy-exif-setupper.exe`:         false,
		ExeName:                          false,
	} {
		if got := IsSetupName(name); got != want {
			t.Errorf("IsSetupName(%q) = %v, want %v", name, got, want)
		}
	}
}
