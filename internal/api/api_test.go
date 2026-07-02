package api

import (
	"fmt"
	"os"
	"testing"
)

func TestDefaultSocketPathUsesEnvOverride(t *testing.T) {
	t.Setenv(socketPathEnv, "/tmp/sherlog-custom.sock")
	t.Setenv("SUDO_UID", "")

	got := DefaultSocketPath()
	if got != "/tmp/sherlog-custom.sock" {
		t.Fatalf("expected env override path, got %q", got)
	}
}

func TestDefaultSocketPathUsesSudoUIDWhenRoot(t *testing.T) {
	t.Setenv(socketPathEnv, "")
	t.Setenv("SUDO_UID", "1234")

	got := DefaultSocketPath()

	if os.Getuid() == 0 {
		want := "/tmp/sherlog-1234.sock"
		if got != want {
			t.Fatalf("expected %q, got %q", want, got)
		}
		return
	}

	want := fmt.Sprintf("/tmp/sherlog-%d.sock", os.Getuid())
	if got != want {
		t.Fatalf("non-root runs should ignore SUDO_UID: expected %q, got %q", want, got)
	}
}

func TestDefaultSocketPathIgnoresInvalidSudoUID(t *testing.T) {
	t.Setenv(socketPathEnv, "")
	t.Setenv("SUDO_UID", "not-a-number")

	got := DefaultSocketPath()
	want := fmt.Sprintf("/tmp/sherlog-%d.sock", os.Getuid())
	if got != want {
		t.Fatalf("expected fallback path %q, got %q", want, got)
	}
}
