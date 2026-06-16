package files

import (
	"os"
	"path/filepath"
	"testing"
)

// isWrite Unit test
// readFlags Unit Test
// getOpenFilesWrite: Intergationstest

func Test_isWrite(t *testing.T) {
	if !isWrite(1) {
		t.Error("isWrite(1) should return true")
	}
	if !isWrite(2) {
		t.Error("isWrite(2) should return true")
	}
	if isWrite(0) {
		t.Error("isWrite(0) should return false")
	}
	if isWrite(4) {
		t.Error("isWrite(4) should return false")
	}
}

// Case 1: check if flags get converted correctly
func Test_readFlags(t *testing.T) {
	// create temporary directiory, that gets deleted after the test
	dir := t.TempDir()

	// build file path
	path := filepath.Join(dir, "fdinfo")

	// content of the file
	content := `pos:    0
	flags: 02000001
	mnt_id: 27
	`
	err := os.WriteFile(path, []byte(content), 0644) //put the content into the file

	got, err := readFlags(path)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := 0200001

	if got != want {
		t.Errorf("readFlags() = %o, want %o", got, want)
	}
}

// Case 2: No flags found

func Test_readFlags_noFlags(t *testing.T) {

	dir := t.TempDir()

	path := filepath.Join(dir, "fdinfo")

	content := `pos:    0
	flags: 02000001
	`
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	_, err = readFlags(path)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// Case 3: Invalid Flags

func Test_readFlags_invalidFlags(t *testing.T) {
	dir := t.TempDir()

	path := filepath.Join(dir, "fdinfo")

	content := `flags: abc
	`

	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	_, err = readFlags(path)

	if err == nil {
		t.Fatal("Expected parse error")
	}
}

// Case 4: File doesn't exist

func Test_readFlags_fileNotFound(t *testing.T) {
	_, err := readFlags("/this/file/does/not/exist")

	if err == nil {
		t.Fatal("expected error")
	}
}
