// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package tidy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"codeberg.org/elkarrde/exifscalpel/xmp"

	"github.com/elkarrde/tidy-exif/internal/meta"
)

func writeTOML(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "c.toml")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadConfig(t *testing.T) {
	cfg, unknown, err := LoadConfig("")
	if err != nil || len(cfg.Replacements) != 0 || unknown != nil {
		t.Fatalf("default: %+v %v %v", cfg, unknown, err)
	}
	cfg, unknown, err = LoadConfig(writeTOML(t, "[replacements]\nCreatorTool = \"x\"\nDocumentID = \"\"\nCreatorTol = \"typo\"\n[replacement]\nSoftware = \"y\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Replacements["CreatorTool"] != "x" || len(cfg.Replacements) != 2 {
		t.Errorf("replacements %v", cfg.Replacements)
	}
	if strings.Join(unknown, ",") != "CreatorTol,[replacement]" {
		t.Errorf("unknown %v", unknown)
	}
	if _, _, err := LoadConfig(filepath.Join(t.TempDir(), "missing.toml")); err == nil {
		t.Error("missing file accepted")
	}
	if _, _, err := LoadConfig(writeTOML(t, "[replacements\n")); err == nil {
		t.Error("broken TOML accepted")
	}
}

// The template must change nothing: every line commented out.
func TestTemplateIsInert(t *testing.T) {
	cfg, unknown, err := LoadConfig(writeTOML(t, ConfigTemplate))
	if err != nil || len(cfg.Replacements) != 0 || len(unknown) != 0 {
		t.Fatalf("template: %v %v %v", cfg.Replacements, unknown, err)
	}
	// …and switching a line on works as the comments say.
	on := strings.Replace(ConfigTemplate, `# CreatorTool        = ""`, `CreatorTool        = "mine"`, 1)
	cfg, _, err = LoadConfig(writeTOML(t, on))
	if err != nil || cfg.Replacements["CreatorTool"] != "mine" {
		t.Fatalf("switched on: %v %v", cfg.Replacements, err)
	}
	for _, f := range Fields {
		if !strings.Contains(ConfigTemplate, "# "+f+" ") {
			t.Errorf("template lacks %s", f)
		}
	}
}

func TestUserConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home) // Linux
	t.Setenv("APPDATA", home)         // Windows
	t.Setenv("HOME", home)            // macOS
	_, path, found, _, err := LoadUserConfig()
	if err != nil || found {
		t.Fatalf("no file: found=%v err=%v", found, err)
	}
	if !strings.HasSuffix(path, filepath.Join("tidy-exif", "tidy-exif.toml")) {
		t.Errorf("path %s", path)
	}
	p, err := EnsureUserConfig()
	if err != nil || p != path {
		t.Fatalf("ensure: %s %v", p, err)
	}
	os.WriteFile(p, []byte("[replacements]\nSoftware = \"kept\"\n"), 0o644)
	if _, err := EnsureUserConfig(); err != nil { // must not overwrite
		t.Fatal(err)
	}
	cfg, _, found, _, err := LoadUserConfig()
	if err != nil || !found || cfg.Replacements["Software"] != "kept" {
		t.Errorf("after ensure: %v %v %v", cfg.Replacements, found, err)
	}
	if crlf("a\nb\r\nc") != "a\r\nb\r\nc" {
		t.Error("crlf")
	}
}

func TestNeedsClean(t *testing.T) {
	r := &meta.FileReport{XMP: &xmp.Fields{CreatorTool: "darkroom", SoftwareAgents: []string{""}}}
	if NeedsClean(r, map[string]string{"CreatorTool": "darkroom"}) {
		t.Error("a replacement already in place counted as work")
	}
	if !NeedsClean(r, nil) {
		t.Error("with no settings, CreatorTool must be emptied")
	}
	r = &meta.FileReport{XMP: &xmp.Fields{SoftwareAgents: []string{"", "Adobe Photoshop"}}}
	if !NeedsClean(r, nil) {
		t.Error("a history agent left over")
	}
	r = &meta.FileReport{ExifSoftware: "Adobe Photoshop Lightroom"}
	if !NeedsClean(r, map[string]string{"Software": "mine"}) || NeedsClean(&meta.FileReport{}, nil) || NeedsClean(nil, nil) {
		t.Error("EXIF Software / empty report")
	}
}
