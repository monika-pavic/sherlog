package files

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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

	want := 0o2000001

	if got != want {
		t.Errorf("readFlags() = %o, want %o", got, want)
	}
}

// Case 2: No flags found

func Test_readFlags_noFlags(t *testing.T) {

	dir := t.TempDir()

	path := filepath.Join(dir, "fdinfo")

	content := `pos:    0
	mnt_id: 27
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

func Test_updateLifetimeTracksOpenCloseAndReopen(t *testing.T) {
	now := time.Unix(1700000000, 0)
	later := now.Add(10 * time.Minute)

	fi := FileInformation{
		OpenFiles: []OpenFile{{Path: "/tmp/file1", Inode: 42}},
		clock:     func() time.Time { return now },
	}

	fi.updateLifetime()
	if fi.OpenFiles[0].life.ClosedAt != nil {
		t.Fatalf("expected newly opened file to have nil ClosedAt")
	}
	if fi.OpenFiles[0].life.OpenedAt != now {
		t.Fatalf("expected opened time to be set to %v, got %v", now, fi.OpenFiles[0].life.OpenedAt)
	}

	fi.OpenFiles = nil
	fi.clock = func() time.Time { return later }
	fi.updateLifetime()

	state, ok := fi.state[42]
	if !ok {
		t.Fatal("expected lifetime state for inode 42")
	}
	if state.ClosedAt == nil || !state.ClosedAt.Equal(later) {
		t.Fatalf("expected closed time to be %v, got %v", later, state.ClosedAt)
	}

	fi.OpenFiles = []OpenFile{{Path: "/tmp/file1", Inode: 42}}
	fi.clock = func() time.Time { return later.Add(5 * time.Minute) }
	fi.updateLifetime()

	reopened := fi.OpenFiles[0].life
	if reopened.ClosedAt != nil {
		t.Fatalf("expected reopened file to have nil ClosedAt, got %v", reopened.ClosedAt)
	}
	if reopened.OpenedAt != later.Add(5*time.Minute) {
		t.Fatalf("expected reopened file to use new opened time, got %v", reopened.OpenedAt)
	}
}
