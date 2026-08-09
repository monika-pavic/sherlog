package kernel

import (
	"fmt"
	"strings"
)

type ModuleInfo struct {
	Name         string
	Timestamp    uint64
	Command      string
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
	InitSize     int64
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
		info.Path = "outside /lib/modules"

		return GetSysModuleInformation(info)
	}
	info.Path = modulePath
	return GetLibModuleInformation(info)
}

// ToString returns a formatted string representation of the ModuleInfo
func (mi *ModuleInfo) ToString() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Module Name:    %s\n", mi.Name))
	sb.WriteString(fmt.Sprintf("Path:           %s\n", mi.Path))

	sb.WriteString(fmt.Sprintf("Timestamp: 		%d\n", mi.Timestamp))
	sb.WriteString(fmt.Sprintf("Size:           %d bytes\n", mi.Size))
	sb.WriteString(fmt.Sprintf("Init Size:      %d bytes\n", mi.InitSize))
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

	if len(mi.UsedBy) > 0 {
		sb.WriteString(fmt.Sprintf("Used By:        %s\n", strings.Join(mi.UsedBy, ", ")))
	}

	if len(mi.Parameters) > 0 {
		sb.WriteString("Parameters:\n")
		for paramName, paramValue := range mi.Parameters {
			sb.WriteString(fmt.Sprintf("  %-20s = %s\n", paramName, paramValue))
		}
	}

	return sb.String()
}
