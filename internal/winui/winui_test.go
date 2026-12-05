// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package winui

import (
	"testing"
	"time"
)

func TestPathsRoundTrip(t *testing.T) {
	in := []string{`C:\Fotografije\Čakovec 1.jpg`, `D:\a b\c.JPEG`}
	out := decodePaths(encodePaths(in))
	if len(out) != 2 || out[0] != in[0] || out[1] != in[1] {
		t.Errorf("round trip %q", out)
	}
	if decodePaths(encodePaths(nil)) != nil {
		t.Error("empty round trip")
	}
}

func TestBatchDone(t *testing.T) {
	t0 := time.Unix(1000, 0)
	if batchDone(t0, t0, t0.Add(Quiet/2)) {
		t.Error("done before Quiet")
	}
	if !batchDone(t0, t0, t0.Add(Quiet)) {
		t.Error("not done after Quiet")
	}
	// Steady arrivals keep it open — but never past Max.
	if !batchDone(t0, t0.Add(Max), t0.Add(Max)) {
		t.Error("not done at Max")
	}
}
