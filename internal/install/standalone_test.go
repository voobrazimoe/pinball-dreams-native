package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRejectUnknownDOSRevision(t *testing.T) {
	for i, name := range []string{"pd.exe", "Pd2.Exe"} {
		src, dst := t.TempDir(), filepath.Join(t.TempDir(), "Data")
		if err := os.WriteFile(filepath.Join(src, name), []byte("MZ"), 0600); err != nil {
			t.Fatal(err)
		}
		if SourceID(src) != i+1 {
			t.Fatal("missed", name)
		}
		if err := EnsureImport(src, dst); err == nil {
			t.Fatal("accepted", name)
		}
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			t.Fatal("left import behind", err)
		}
	}
}
