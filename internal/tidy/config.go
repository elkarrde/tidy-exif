// SPDX-License-Identifier: MPL-2.0
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package tidy

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BurntSushi/toml"

	"github.com/elkarrde/tidy-exif/internal/meta"
)

// Fields are the names [replacements] accepts, in the order the template and
// the message boxes list them.
var Fields = []string{
	"CreatorTool",
	"MetadataDate",
	"DocumentID",
	"InstanceID",
	"OriginalDocumentID",
	"SoftwareAgent",
	"Software", // EXIF IFD0 Software tag (0x0131), Adobe values only
}

func knownField(k string) bool {
	for _, f := range Fields {
		if f == k {
			return true
		}
	}
	return false
}

// Config holds per-field replacement values from a TOML config file. A field
// absent from Replacements is emptied.
type Config struct {
	Replacements map[string]string
}

// LoadConfig reads replacement values from the TOML file at path; "" gives the
// default (empty every field). Unknown keys are dropped and returned as
// unknown, so the caller decides: the CLI warns, the right-click app stops.
func LoadConfig(path string) (cfg Config, unknown []string, err error) {
	cfg = Config{Replacements: map[string]string{}}
	if path == "" {
		return cfg, nil, nil
	}
	if _, err := os.Stat(path); err != nil {
		return cfg, nil, fmt.Errorf("config file not found: %s", path)
	}
	var raw struct {
		Replacements map[string]string `toml:"replacements"`
	}
	md, err := toml.DecodeFile(path, &raw)
	if err != nil {
		return cfg, nil, fmt.Errorf("config: %w", err)
	}
	for k, v := range raw.Replacements {
		if !knownField(k) {
			unknown = append(unknown, k)
			continue
		}
		cfg.Replacements[k] = v
	}
	// Keys outside [replacements] (a misspelt table, say) would otherwise be
	// ignored without a word.
	seen := map[string]bool{}
	for _, k := range md.Undecoded() {
		if len(k) == 0 || k[0] == "replacements" {
			continue
		}
		name := k[0] // a whole unknown table once, as "[name]"
		if len(k) > 1 || md.Type(k[0]) == "Hash" {
			name = "[" + k[0] + "]"
		}
		if !seen[name] {
			seen[name] = true
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	return cfg, unknown, nil
}

// UserConfigPath is the right-click app's settings file:
// %APPDATA%\tidy-exif\tidy-exif.toml on Windows (~/.config/tidy-exif/… on
// Linux). It belongs to the user, so updates and uninstalling leave it alone.
func UserConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "tidy-exif", "tidy-exif.toml"), nil
}

// LoadUserConfig reads UserConfigPath if it exists. found is false (and cfg
// the default) when there is no file; any other trouble is an error.
func LoadUserConfig() (cfg Config, path string, found bool, unknown []string, err error) {
	cfg = Config{Replacements: map[string]string{}}
	path, err = UserConfigPath()
	if err != nil {
		return cfg, "", false, nil, err
	}
	if _, statErr := os.Stat(path); errors.Is(statErr, os.ErrNotExist) {
		return cfg, path, false, nil, nil
	}
	cfg, unknown, err = LoadConfig(path)
	return cfg, path, err == nil, unknown, err
}

// ConfigTemplate is what a new settings file starts as: every line commented
// out, so creating it changes nothing until a line is switched on.
const ConfigTemplate = `# tidy-exif settings: replacement values instead of empty fields.
#
# Every field is emptied unless a line below sets a value. Remove the "#"
# in front of a line and put the value between the quotes, e.g.
#   CreatorTool = "my camera workflow"
# Leave the quotes empty (or the line commented out) to keep emptying it.

[replacements]
# CreatorTool        = ""
# MetadataDate       = ""
# DocumentID         = ""
# InstanceID         = ""
# OriginalDocumentID = ""
# SoftwareAgent      = ""
# Software           = ""   # EXIF Software tag; Adobe values only
`

// EnsureUserConfig creates the settings file from ConfigTemplate if it doesn't
// exist yet, and returns its path. An existing file is never touched.
func EnsureUserConfig() (string, error) {
	path, err := UserConfigPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	text := ConfigTemplate
	if filepath.Separator == '\\' { // Notepad edits it
		text = crlf(text)
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return "", err
	}
	return path, f.Close()
}

func crlf(s string) string {
	out := make([]byte, 0, len(s)+64)
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' && (i == 0 || s[i-1] != '\r') {
			out = append(out, '\r')
		}
		out = append(out, s[i])
	}
	return string(out)
}

// NeedsClean reports whether cleaning with replacements would change r: some
// target field differs from the value it should end up with (its replacement,
// or empty). Unlike r.HasAdobeData it doesn't count a replacement value already
// in place as vendor metadata, so a file the settings wrote isn't offered for
// cleaning again on every right-click.
func NeedsClean(r *meta.FileReport, replacements map[string]string) bool {
	if r == nil {
		return false
	}
	want := func(field string) string { return replacements[field] } // absent: ""
	if x := r.XMP; x != nil {
		for _, f := range [][2]string{
			{x.CreatorTool, "CreatorTool"},
			{x.MetadataDate, "MetadataDate"},
			{x.DocumentID, "DocumentID"},
			{x.InstanceID, "InstanceID"},
			{x.OriginalDocumentID, "OriginalDocumentID"},
		} {
			if f[0] != want(f[1]) {
				return true
			}
		}
		for _, a := range x.SoftwareAgents {
			if a != want("SoftwareAgent") {
				return true
			}
		}
	}
	// ExifSoftware is only ever an Adobe value (meta reads nothing else).
	return r.ExifSoftware != "" && r.ExifSoftware != want("Software")
}
