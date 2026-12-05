// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:build windows

package shellmenu

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

// InstallAt registers every verb for exe (idempotent: re-running refreshes).
func InstallAt(exe string) error {
	for _, k := range verbKeys() {
		verb, _, err := registry.CreateKey(registry.CURRENT_USER, k.path, registry.SET_VALUE)
		if err != nil {
			return fmt.Errorf("shellmenu: create %s: %w", k.path, err)
		}
		for name, value := range map[string]string{
			"":                 Label,
			"MultiSelectModel": "Document",
			"Icon":             iconValue(exe),
		} {
			if err := verb.SetStringValue(name, value); err != nil {
				verb.Close()
				return fmt.Errorf("shellmenu: set %s\\%q: %w", k.path, name, err)
			}
		}
		verb.Close()
		cmd, _, err := registry.CreateKey(registry.CURRENT_USER, k.command(), registry.SET_VALUE)
		if err != nil {
			return fmt.Errorf("shellmenu: create %s: %w", k.command(), err)
		}
		err = cmd.SetStringValue("", commandValue(exe, k.placeholder))
		cmd.Close()
		if err != nil {
			return fmt.Errorf("shellmenu: set %s: %w", k.command(), err)
		}
	}
	return nil
}

// Registered reports whether every verb is present.
func Registered() bool {
	for _, k := range verbKeys() {
		key, err := registry.OpenKey(registry.CURRENT_USER, k.command(), registry.QUERY_VALUE)
		if err != nil {
			return false
		}
		v, _, err := key.GetStringValue("")
		key.Close()
		if err != nil || v == "" {
			return false
		}
	}
	return true
}

// Uninstall removes our verb keys only (command first: DeleteKey needs a key
// without subkeys). Absent keys are fine.
func Uninstall() error {
	for _, k := range verbKeys() {
		for _, p := range []string{k.command(), k.path} {
			if err := registry.DeleteKey(registry.CURRENT_USER, p); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("shellmenu: delete %s: %w", p, err)
			}
		}
	}
	return nil
}
