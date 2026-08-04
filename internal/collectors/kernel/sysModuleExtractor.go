package kernel

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func GetSysModuleInformation(info *ModuleInfo) (*ModuleInfo, error) {
	moduleName := info.Name
	basePath := filepath.Join("/sys/module", moduleName)

	// Check if module directory exists
	if _, err := os.Stat(basePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("module %q not found in /sys/module", moduleName)
	} else if err != nil {
		return nil, fmt.Errorf("error accessing module directory: %w", err)
	}

	var err error

	// Read refcnt
	info.RefCount, err = readIntFile(filepath.Join(basePath, "refcnt"))
	if err != nil {
		return nil, fmt.Errorf("failed to read refcnt: %w", err)
	}

	// Read coresize
	info.Size, err = readInt64File(filepath.Join(basePath, "coresize"))
	if err != nil {
		return nil, fmt.Errorf("failed to read coresize: %w", err)
	}

	// Read initsize
	info.InitSize, err = readInt64File(filepath.Join(basePath, "initsize"))
	if err != nil {
		return nil, fmt.Errorf("failed to read initsize: %w", err)
	}

	return info, nil
}

// readIntFile reads a file and returns its contents as an integer
func readIntFile(filePath string) (int, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return 0, fmt.Errorf("error reading %q: %w", filePath, err)
	}

	// Trim whitespace and newlines
	value := strings.TrimSpace(string(data))

	// Parse as integer
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %q as integer: %w", value, err)
	}

	return intValue, nil
}

func readInt64File(filePath string) (int64, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return 0, fmt.Errorf("error reading %q: %w", filePath, err)
	}

	// Trim whitespace and newlines
	value := strings.TrimSpace(string(data))

	// Parse as integer
	intValue, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %q as integer: %w", value, err)
	}

	return intValue, nil
}
