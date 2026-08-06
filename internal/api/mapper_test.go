package api

import (
	"testing"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	kernelcollector "gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/kernel"
)

func TestCalculateScoreCountsWriteAccessAndNetwork(t *testing.T) {
	pc := &ProcessCandidate{
		DevInput: &DevInputEvidence{
			NetworkConnections: []NetworkConnection{{PID: 1}},
			OpenFiles:          []OpenFile{{Path: "/tmp/x", Inode: 1, Access: "write"}},
		},
	}

	got := calculateScore(pc)
	if got != 50 {
		t.Fatalf("expected score 50, got %d", got)
	}
}

func TestMapCandidateIncludesKernelModuleInfo(t *testing.T) {
	candidate := &candidates.KernelCandidate{
		PID:        1234,
		ModuleName: "demo_module",
		Timestamp:  987654321,
		ModuleInfo: kernelcollector.ModuleInfo{
			Name:      "demo_module",
			Timestamp: 987654321,
			Command:   "modprobe",
			Path:      "/lib/modules/demo_module.ko",
			License:   "GPL",
			LoadState: "live",
			RefCount:  1,
			Size:      16384,
		},
	}

	got := MapCandidate(candidate)

	if got.Kernel == nil {
		t.Fatal("expected kernel evidence")
	}

	if got.Kernel.ModuleInfo == nil {
		t.Fatal("expected kernel module info")
	}

	if got.Kernel.ModuleInfo.Name != "demo_module" {
		t.Fatalf(
			"module name = %q, want %q",
			got.Kernel.ModuleInfo.Name,
			"demo_module",
		)
	}

	if got.Kernel.ModuleInfo.Path != "/lib/modules/demo_module.ko" {
		t.Fatalf(
			"module path = %q, want %q",
			got.Kernel.ModuleInfo.Path,
			"/lib/modules/demo_module.ko",
		)
	}
}
