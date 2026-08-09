package check

import (
	"testing"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/kernel"
)

func TestOutsideLibModuleCheck(t *testing.T) {
	t.Run("returns true when module path is outside /lib/modules", func(t *testing.T) {
		candidate := &candidates.KernelCandidate{
			ModuleInfo: kernel.ModuleInfo{Path: "outside /lib/modules"},
		}

		if !OutsideLibModuleCheck(candidate) {
			t.Fatal("expected OutsideLibModuleCheck to return true for a module path outside /lib/modules")
		}
	})

	t.Run("returns false when module path is inside /lib/modules", func(t *testing.T) {
		candidate := &candidates.KernelCandidate{
			ModuleInfo: kernel.ModuleInfo{Path: "/lib/modules/some_module.ko"},
		}

		if OutsideLibModuleCheck(candidate) {
			t.Fatal("expected OutsideLibModuleCheck to return false for a module path inside /lib/modules")
		}
	})
}

func TestNoRefrencesCheck(t *testing.T) {
	t.Run("returns true when module has no references", func(t *testing.T) {
		candidate := &candidates.KernelCandidate{
			ModuleInfo: kernel.ModuleInfo{RefCount: 0},
		}

		if !NoReferencesCheck(candidate) {
			t.Fatal("expected NoRefrencesCheck to return true for a module with no references")
		}
	})

	t.Run("returns false when module has references", func(t *testing.T) {
		candidate := &candidates.KernelCandidate{
			ModuleInfo: kernel.ModuleInfo{RefCount: 5},
		}

		if NoReferencesCheck(candidate) {
			t.Fatal("expected NoRefrencesCheck to return false for a module with references")
		}
	})
}

func TestNoLicenceCheck(t *testing.T) {
	t.Run("returns true when module has no license", func(t *testing.T) {
		candidate := &candidates.KernelCandidate{
			ModuleInfo: kernel.ModuleInfo{License: ""},
		}

		if !NoLicenseCheck(candidate) {
			t.Fatal("expected NoLicenceCheck to return true for a module with no license")
		}
	})

	t.Run("returns false when module has a license", func(t *testing.T) {
		candidate := &candidates.KernelCandidate{
			ModuleInfo: kernel.ModuleInfo{License: "GPL"},
		}

		if NoLicenseCheck(candidate) {
			t.Fatal("expected NoLicenceCheck to return false for a module with a license")
		}
	})
}
