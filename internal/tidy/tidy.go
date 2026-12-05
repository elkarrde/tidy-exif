// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// Package tidy is the per-file work both front ends share: the CLI
// (cmd/tidy-exif) and the Windows right-click app (cmd/tidy-exif-win). It turns
// the paths a user handed over into a list of JPEGs, inspects each one, and
// writes the cleaned copy back. The metadata policy itself lives in
// internal/meta; the front ends only decide how to report.
package tidy

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/elkarrde/tidy-exif/internal/meta"
)

// Version is the single source of truth for both commands (and `make dist`).
const Version = "0.3.0"

// Extensions are the file types tidy-exif works on (lowercase, with the dot).
var Extensions = []string{".jpg", ".jpeg"}

// IsJPEG reports whether path has one of Extensions, case-insensitively.
func IsJPEG(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, e := range Extensions {
		if ext == e {
			return true
		}
	}
	return false
}

// Collect expands paths — files and folders, in any mix — into the sorted,
// de-duplicated list of JPEGs they name. A folder contributes the JPEGs directly
// inside it (no recursion, like `--dir`). Files that are not JPEGs are ignored;
// paths that cannot be read are returned as problems, one line each.
func Collect(paths []string) (files []string, problems []string) {
	seen := map[string]bool{}
	add := func(p string) {
		key := strings.ToLower(filepath.Clean(p)) // Windows paths are case-insensitive
		if !seen[key] {
			seen[key] = true
			files = append(files, p)
		}
	}
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", p, err))
			continue
		}
		if !fi.IsDir() {
			if IsJPEG(p) {
				add(p)
			}
			continue
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", p, err))
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && IsJPEG(e.Name()) {
				add(filepath.Join(p, e.Name()))
			}
		}
	}
	sort.Strings(files)
	return files, problems
}

// Inspect reads path and reports its Adobe metadata. The bytes are returned so
// Clean can work on exactly what was inspected.
func Inspect(path string) ([]byte, *meta.FileReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	report, err := meta.InspectJPEG(data)
	if err != nil {
		return nil, nil, err
	}
	return data, report, nil
}

// Clean writes the cleaned form of data (path's current contents) back to path,
// keeping its permissions. With backup, the original is first copied to
// path+".bak"; if that fails, path is left untouched.
func Clean(path string, data []byte, replacements map[string]string, backup bool) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if backup {
		if err := CopyFile(path, path+".bak"); err != nil {
			return fmt.Errorf("backup failed: %w", err)
		}
	}
	_, result, err := meta.CleanJPEG(data, replacements)
	if err != nil {
		return err
	}
	return os.WriteFile(path, result, info.Mode())
}

// CopyFile copies src to dst, preserving the source file's permissions.
func CopyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, info.Mode())
}

// Summary is a one-line description of what a report found, for listings:
// the XMP CreatorTool if set, else the Exif Software, else the first history
// agent — whichever names the Adobe program best.
func Summary(r *meta.FileReport) string {
	if r == nil {
		return ""
	}
	if r.XMP != nil && r.XMP.CreatorTool != "" {
		return r.XMP.CreatorTool
	}
	if r.ExifSoftware != "" {
		return r.ExifSoftware
	}
	if r.XMP != nil {
		for _, a := range r.XMP.SoftwareAgents {
			if a != "" {
				return a
			}
		}
	}
	return "Adobe document IDs"
}
