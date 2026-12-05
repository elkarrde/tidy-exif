// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package main

import (
	"fmt"
	"os"

	"github.com/elkarrde/tidy-exif/internal/tidy"
)

// loadConfig reads --config (internal/tidy does the work). Only the path given
// counts: the CLI never picks up the right-click app's settings file, so
// scripts keep doing what they did. Unknown keys are warned about and ignored.
func loadConfig(path string) (tidy.Config, error) {
	cfg, unknown, err := tidy.LoadConfig(path)
	for _, k := range unknown {
		fmt.Fprintf(os.Stderr, "tidy-exif: warning: unknown config key %q (ignored)\n", k)
	}
	return cfg, err
}
