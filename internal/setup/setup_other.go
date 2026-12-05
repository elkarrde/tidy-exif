// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:build !windows

package setup

// InstallDir is unsupported off Windows.
func InstallDir() (string, error) { return "", ErrUnsupported }

// Install is unsupported off Windows.
func Install(string) (string, error) { return "", ErrUnsupported }

// Uninstall is unsupported off Windows.
func Uninstall() error { return ErrUnsupported }

// RemoveSelf has nothing to remove off Windows.
func RemoveSelf() error { return nil }
