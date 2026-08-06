package kernel

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

func GetLibModuleInformation(info *ModuleInfo) (*ModuleInfo, error) {
	// Extract metadata from the .ko binary file
	if err := info.extractMetadataFromBinary(info.Path); err != nil {
		logger.AppLogger.Error("failed to extract metadata from binary:", err)
	}
	// Get runtime information from sysfs (if module is loaded)
	if err := info.getRuntimeInfo(info.Name); err != nil {
		// Don't fail if module isn't loaded; some info might still be available
		logger.AppLogger.Error("could not get runtime info:", err)
	}
	usedBy, err := getModuleUsedBy(info.Name)
	if err != nil {
		logger.AppLogger.Error("failed to get usedBy - modules:", err)
	}
	info.UsedBy = usedBy

	return info, nil
}

// extractMetadataFromBinary uses strings command to extract metadata from the .ko file
func (mi *ModuleInfo) extractMetadataFromBinary(filename string) error {
	// Use strings command to extract readable strings from the binary
	cmd := exec.Command("strings", filename)
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("strings command failed: %w", err)
	}

	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()

		// Parse key=value pairs from .modinfo section
		if strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 {
				continue
			}

			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			switch key {
			case "author":
				mi.Author = value
			case "license":
				mi.License = value
			case "description":
				mi.Description = value
			case "version":
				mi.Version = value
			case "depends":
				if value != "" {
					mi.Dependencies = strings.Split(value, ",")
					for i := range mi.Dependencies {
						mi.Dependencies[i] = strings.TrimSpace(mi.Dependencies[i])
					}
				}
			case "alias":
				mi.Aliases = append(mi.Aliases, value)
			case "parm":
				// Format: parm=param_name:description
				if idx := strings.Index(value, ":"); idx != -1 {
					paramName := value[:idx]
					paramDesc := value[idx+1:]
					mi.Parameters[paramName] = paramDesc
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	// Get file size
	fileInfo, err := os.Stat(filename)
	if err == nil {
		mi.Size = fileInfo.Size()
	}

	return nil
}

// getRuntimeInfo retrieves runtime information from /sys/module/
func (mi *ModuleInfo) getRuntimeInfo(moduleName string) error {
	sysPath := filepath.Join("/sys/module", moduleName)

	// Check if module is loaded
	if _, err := os.Stat(sysPath); err != nil {
		return fmt.Errorf("module not loaded or sysfs not available: %w", err)
	}

	// Get reference count
	refcntPath := filepath.Join(sysPath, "refcnt")
	if refcntData, err := os.ReadFile(refcntPath); err == nil {
		fmt.Sscanf(string(refcntData), "%d", &mi.RefCount)
	}

	// Get load state
	initstatePath := filepath.Join(sysPath, "initstate")
	if initstateData, err := os.ReadFile(initstatePath); err == nil {
		mi.LoadState = strings.TrimSpace(string(initstateData))
	}

	// Get module holders (modules that depend on this one)
	holdersPath := filepath.Join(sysPath, "holders")
	if entries, err := os.ReadDir(holdersPath); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				mi.Holders = append(mi.Holders, entry.Name())
			}
		}
	}
	// Get module parameters and their current values
	paramsPath := filepath.Join(sysPath, "parameters")
	if entries, err := os.ReadDir(paramsPath); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				paramPath := filepath.Join(paramsPath, entry.Name())
				if paramData, err := os.ReadFile(paramPath); err == nil {
					mi.Parameters[entry.Name()] = strings.TrimSpace(string(paramData))
				}
			}
		}
	}

	return nil
}

// GetModuleUsedBy retrieves which modules are using this module
func getModuleUsedBy(moduleName string) ([]string, error) {
	// Check /proc/modules for used_by information
	modinfoOutput, err := exec.Command("lsmod").Output()
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(bytes.NewReader(modinfoOutput))
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) >= 3 && fields[0] == moduleName {
			// Last field contains used_by modules
			usedby := strings.Split(fields[len(fields)-1], ",")
			return usedby, nil
		}
	}

	return []string{}, nil
}
