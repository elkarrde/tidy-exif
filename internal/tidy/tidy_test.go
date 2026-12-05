// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package tidy

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"codeberg.org/elkarrde/exifscalpel/jpeg"
)

const adobeXMP = `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/">
  <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
    <rdf:Description rdf:about=""
        xmlns:xmp="http://ns.adobe.com/xap/1.0/"
        xmlns:xmpMM="http://ns.adobe.com/xap/1.0/mm/"
        xmp:CreatorTool="Adobe Lightroom Classic 13.0"
        xmpMM:DocumentID="xmp.did:abc123"/>
  </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>`

func adobeJPEG(t *testing.T) []byte {
	t.Helper()
	payload := append([]byte("http://ns.adobe.com/xap/1.0/\x00"), adobeXMP...)
	var buf bytes.Buffer
	if err := jpeg.Write(&buf, []jpeg.Segment{{Marker: 0xE1, Data: payload}}, []byte{0xFF, 0xD9}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCollect(t *testing.T) {
	tmp := t.TempDir()
	sub := filepath.Join(tmp, "folder")
	if err := os.MkdirAll(filepath.Join(sub, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	bare := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	write(t, filepath.Join(tmp, "a.jpg"), bare)
	write(t, filepath.Join(tmp, "notes.txt"), []byte("x"))
	write(t, filepath.Join(sub, "B.JPEG"), bare)
	write(t, filepath.Join(sub, "c.jpg"), bare)
	write(t, filepath.Join(sub, "nested", "deep.jpg"), bare)

	files, problems := Collect([]string{
		filepath.Join(tmp, "a.jpg"),
		filepath.Join(tmp, "notes.txt"),   // not a JPEG: ignored
		sub,                               // folder: its JPEGs, not nested ones
		filepath.Join(sub, "c.jpg"),       // already named by the folder
		filepath.Join(tmp, "missing.jpg"), // a problem
	})
	want := []string{filepath.Join(tmp, "a.jpg"), filepath.Join(sub, "B.JPEG"), filepath.Join(sub, "c.jpg")}
	if len(files) != len(want) {
		t.Fatalf("files %v, want %v", files, want)
	}
	for i := range want {
		if files[i] != want[i] {
			t.Errorf("files[%d] = %s, want %s", i, files[i], want[i])
		}
	}
	if len(problems) != 1 {
		t.Errorf("problems %v", problems)
	}
}

func TestInspectAndClean(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "x.jpg")
	orig := adobeJPEG(t)
	write(t, path, orig)

	data, report, err := Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	if !report.HasAdobeData() {
		t.Fatal("fixture has no Adobe data")
	}
	if got := Summary(report); got != "Adobe Lightroom Classic 13.0" {
		t.Errorf("Summary = %q", got)
	}
	if err := Clean(path, data, nil, true); err != nil {
		t.Fatal(err)
	}

	bak, err := os.ReadFile(path + ".bak")
	if err != nil || !bytes.Equal(bak, orig) {
		t.Errorf("backup missing or different (err %v)", err)
	}
	_, after, err := Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.HasAdobeData() {
		t.Error("still has Adobe data after Clean")
	}
	cleaned, _ := os.ReadFile(path)
	if len(cleaned) != len(orig) {
		t.Errorf("length changed: %d -> %d", len(orig), len(cleaned))
	}
}

func TestCopyFile(t *testing.T) {
	tmp := t.TempDir()
	src, dst := filepath.Join(tmp, "src.jpg"), filepath.Join(tmp, "dst.jpg")
	write(t, src, []byte("test content for copy"))
	if err := CopyFile(src, dst); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(dst)
	if string(got) != "test content for copy" {
		t.Errorf("copied content %q", got)
	}
	if err := CopyFile(filepath.Join(tmp, "missing.jpg"), dst); err == nil {
		t.Error("expected error copying missing source")
	}
}
