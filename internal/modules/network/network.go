package network

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type SocketAccess struct {
	Sockets []string
}

func AnalyzeProcess(pid int) SocketAccess {
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return SocketAccess{}
	}

	var sockets []string
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join(fdDir, entry.Name()))
		if err != nil {
			continue
		}
		target = strings.TrimSuffix(target, " (deleted)")
		if strings.HasPrefix(target, "socket:") {
			sockets = append(sockets, target)
		}
	}

	return SocketAccess{Sockets: compactStrings(sockets)}
}

func compactStrings(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
