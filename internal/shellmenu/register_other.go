// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

//go:build !windows

package shellmenu

// InstallAt is unsupported off Windows.
func InstallAt(string) error { return ErrUnsupported }

// Registered reports false off Windows.
func Registered() bool { return false }

// Uninstall is unsupported off Windows.
func Uninstall() error { return ErrUnsupported }
