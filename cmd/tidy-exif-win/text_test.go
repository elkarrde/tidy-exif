// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestConfirmText(t *testing.T) {
	found := []finding{{path: "/p/a.jpg", what: "Adobe Lightroom Classic 13.0"}}
	if got := confirmText(found, 1); !strings.HasPrefix(got, "Remove the vendor metadata from 1 JPEG?") || !strings.Contains(got, "a.jpg — Adobe Lightroom") {
		t.Errorf("one:\n%s", got)
	}
	if got := confirmText(found, 3); !strings.Contains(got, "from 1 of 3 JPEGs?") {
		t.Errorf("some:\n%s", got)
	}
	var many []finding
	for i := 0; i < listMax+5; i++ {
		many = append(many, finding{path: fmt.Sprintf("/p/%d.jpg", i), what: "Adobe Photoshop"})
	}
	if got := confirmText(many, len(many)); !strings.Contains(got, "… and 5 more") {
		t.Errorf("many:\n%s", got)
	}
}

func TestNothingAndDoneText(t *testing.T) {
	if got := nothingText(0, nil); got != "No JPEG files were selected." {
		t.Errorf("%q", got)
	}
	if got := nothingText(4, []string{"x.jpg: denied"}); !strings.Contains(got, "None of the 4") || !strings.Contains(got, "1 file could not") {
		t.Errorf("%q", got)
	}
	if got := doneText(2, nil); got != "Removed the vendor metadata from 2 JPEGs." {
		t.Errorf("%q", got)
	}
}

func TestLooksLikeFlag(t *testing.T) {
	for s, want := range map[string]bool{"-install": true, "--uninstall": true, "/install": true, `C:\a.jpg`: false, "/home/x/a.jpg": false, "/a.jpg": false} {
		if looksLikeFlag(s) != want {
			t.Errorf("looksLikeFlag(%q) != %v", s, want)
		}
	}
}
