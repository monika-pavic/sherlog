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

type ModuleInfo struct {
	Name         string
	Filename     string
	Path         string
	License      string
	Author       string
	Description  string
	Version      string
	Parameters   map[string]string
	Dependencies []string
	Aliases      []string
	RefCount     int
	LoadState    string
	Holders      []string
	Size         int64
	UsedBy       []string
}

func GetModuleInformation(moduleName string) (*ModuleInfo, error) {
	info := &ModuleInfo{
		Name:         moduleName,
		Parameters:   make(map[string]string),
		Dependencies: []string{},
		Aliases:      []string{},
		Holders:      []string{},
		UsedBy:       []string{},
	}
	// Get the module filename using modinfo command
	modulePath, err := FindModuleFile(moduleName)
	if err != nil {
		info.Filename = "outside /lib"
		return info, nil
	}

	info.Filename = modulePath

	// Extract metadata from the .ko binary file
	if err := info.extractMetadataFromBinary(modulePath); err != nil {
		logger.AppLogger.Error("failed to extract metadata from binary:", err)
	}
	// Get runtime information from sysfs (if module is loaded)
	if err := info.getRuntimeInfo(moduleName); err != nil {
		// Don't fail if module isn't loaded; some info might still be available
		logger.AppLogger.Error("could not get runtime info:", err)
	}
	usedBy, err := getModuleUsedBy(moduleName)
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

// ToString returns a formatted string representation of the ModuleInfo
func (mi *ModuleInfo) ToString() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Module Name:    %s\n", mi.Name))
	sb.WriteString(fmt.Sprintf("Filename:       %s\n", mi.Filename))
	sb.WriteString(fmt.Sprintf("Size:           %d bytes\n", mi.Size))
	sb.WriteString(fmt.Sprintf("License:        %s\n", mi.License))
	sb.WriteString(fmt.Sprintf("Author:         %s\n", mi.Author))
	sb.WriteString(fmt.Sprintf("Description:    %s\n", mi.Description))
	sb.WriteString(fmt.Sprintf("Version:        %s\n", mi.Version))

	if len(mi.Dependencies) > 0 {
		sb.WriteString(fmt.Sprintf("Dependencies:   %s\n", strings.Join(mi.Dependencies, ", ")))
	}

	if len(mi.Aliases) > 0 {
		sb.WriteString(fmt.Sprintf("Aliases:        %s\n", strings.Join(mi.Aliases, ", ")))
	}

	if mi.LoadState != "" {
		sb.WriteString(fmt.Sprintf("Load State:     %s\n", mi.LoadState))
		sb.WriteString(fmt.Sprintf("Ref Count:      %d\n", mi.RefCount))
	}

	if len(mi.Holders) > 0 {
		sb.WriteString(fmt.Sprintf("Holders:        %s\n", strings.Join(mi.Holders, ", ")))
	}

	if len(mi.Parameters) > 0 {
		sb.WriteString("Parameters:\n")
		for paramName, paramValue := range mi.Parameters {
			sb.WriteString(fmt.Sprintf("  %-20s = %s\n", paramName, paramValue))
		}
	}

	return sb.String()
}
