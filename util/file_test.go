package util

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFromFile(t *testing.T) {
	content := "the content of a factor file"
	path := filepath.Join(t.TempDir(), "factor")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	got, err := ReadFromFile(path)
	if err != nil || string(got) != content {
		t.Errorf("got %q, %v expected %q", string(got), err, content)
	}

	_, err = ReadFromFile(filepath.Join(path, "no", "such", "file"))
	if err == nil || !strings.Contains(err.Error(), "read the factor file") {
		t.Errorf("got %v expected a read error", err)
	}
}

// A factor is a small file. One at the cap is read whole, one byte more and
// the read stops at the cap instead of going on to the end of the memory.
func TestReadFromFileCapsSize(t *testing.T) {
	// a sparse file, it takes no room and no time to make
	path := filepath.Join(t.TempDir(), "big")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	must(t, os.Truncate(path, maxFactorSize))
	got, err := ReadFromFile(path)
	if err != nil || len(got) != maxFactorSize {
		t.Errorf("got %v bytes, %v expected the file of %v bytes to be read", len(got), err, maxFactorSize)
	}

	must(t, os.Truncate(path, maxFactorSize+1))
	if _, err := ReadFromFile(path); err == nil || !strings.Contains(err.Error(), "is larger than") {
		t.Errorf("got %v expected the file over the cap to be refused", err)
	}
}

// The endless file is the case the cap is for.
func TestReadFromFileEndlessFile(t *testing.T) {
	if _, err := os.Stat("/dev/zero"); err != nil {
		t.Skip("no /dev/zero here")
	}

	if _, err := ReadFromFile("/dev/zero"); err == nil || !strings.Contains(err.Error(), "is larger than") {
		t.Errorf("got %v expected /dev/zero to be refused", err)
	}
}

func must(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}
