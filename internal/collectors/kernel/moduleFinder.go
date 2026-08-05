package kernel

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func FindModuleFile(moduleName string) (string, error) {
	modulesDir := "/lib/modules"

	// Check if /lib/modules exists
	if _, err := os.Stat(modulesDir); err != nil {
		return "", fmt.Errorf("modules directory not found: %w", err)
	}

	// Read kernel versions in /lib/modules/
	kernelVersions, err := os.ReadDir(modulesDir)
	if err != nil {
		return "", fmt.Errorf("failed to read modules directory: %w", err)
	}

	// Search through each kernel version
	for _, versionEntry := range kernelVersions {
		if !versionEntry.IsDir() {
			continue
		}

		kernelVersion := versionEntry.Name()
		kernelModulesPath := filepath.Join(modulesDir, kernelVersion, "kernel")

		// Check if kernel subdirectory exists
		if _, err := os.Stat(kernelModulesPath); err != nil {
			continue
		}

		// Recursively search for the module file
		modulePath, err := searchModuleInDirectory(kernelModulesPath, moduleName)
		if err == nil {
			return modulePath, nil
		}
	}

	return "", fmt.Errorf("module %s not found in any kernel version", moduleName)
}

// searchModuleInDirectory recursively searches for a module file in a directory
func searchModuleInDirectory(dir string, moduleName string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}

	for _, entry := range entries {
		fullPath := filepath.Join(dir, entry.Name())

		if entry.IsDir() {
			// Recursively search subdirectories
			if result, err := searchModuleInDirectory(fullPath, moduleName); err == nil {
				return result, nil
			}
			continue
		}

		// Check if this file matches the module name
		filename := entry.Name()

		// Match against possible extensions: .ko, .ko.xz, .ko.gz, etc.
		if isModuleFile(filename, moduleName) {
			return fullPath, nil
		}
	}

	return "", fmt.Errorf("module not found in %s", dir)
}

// isModuleFile checks if a filename matches the module name with any valid extension
func isModuleFile(filename string, moduleName string) bool {
	// Normalize the module name (replace underscores/hyphens)
	normalizedModule := strings.ReplaceAll(moduleName, "-", "_")

	// Check for exact match with various compression formats
	validNames := []string{
		normalizedModule + ".ko",
		normalizedModule + ".ko.xz",
		normalizedModule + ".ko.gz",
		normalizedModule + ".ko.bz2",
		normalizedModule + ".ko.zst",
	}

	for _, validName := range validNames {
		if filename == validName {
			return true
		}
	}

	return false
}
