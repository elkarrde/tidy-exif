// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package shellmenu

import (
	"strings"
	"testing"
)

func TestVerbKeys(t *testing.T) {
	keys := verbKeys()
	if len(keys) != len(Extensions)+2 {
		t.Fatalf("%d keys", len(keys))
	}
	for _, k := range keys {
		if !strings.HasPrefix(k.path, `Software\Classes\`) || !strings.HasSuffix(k.path, `\shell\tidy-exif`) {
			t.Errorf("key %q", k.path)
		}
	}
	if !strings.Contains(keys[0].path, `SystemFileAssociations\.jpg\`) {
		t.Errorf("first key %q", keys[0].path)
	}
	// The folder-background verb gets the folder through %V; %1 there is empty.
	if last := keys[len(keys)-1]; !strings.Contains(last.path, `Directory\Background`) || last.placeholder != "%V" {
		t.Errorf("background key %+v", last)
	}
	if got := commandValue(`C:\A B\tidy-exifw.exe`, "%1"); got != `"C:\A B\tidy-exifw.exe" "%1"` {
		t.Errorf("command %q", got)
	}
}
