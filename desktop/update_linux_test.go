package main

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

// The .tar.gz update takes the sockmnezia program out of the release archive, executable (D48).
func TestUntarBinary(t *testing.T) {
	dir := t.TempDir()
	arc := filepath.Join(dir, "u.tar.gz")
	f, _ := os.Create(arc)
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{
		"sockmnezia-desktop-0.2.0-linux-x64/sockmnezia.desktop": "[Desktop Entry]",
		"sockmnezia-desktop-0.2.0-linux-x64/sockmnezia":         "new program",
	} {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	f.Close()

	dst := filepath.Join(dir, "sockmnezia.new")
	if err := untarBinary(arc, dst); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(dst)
	st, _ := os.Stat(dst)
	if string(b) != "new program" || st.Mode().Perm()&0o100 == 0 {
		t.Fatalf("%q %v", b, st.Mode())
	}

	empty := filepath.Join(dir, "e.tar.gz")
	g, _ := os.Create(empty)
	gz = gzip.NewWriter(g)
	tar.NewWriter(gz).Close()
	gz.Close()
	g.Close()
	if untarBinary(empty, dst) == nil {
		t.Fatal("archive without the program accepted")
	}
}
