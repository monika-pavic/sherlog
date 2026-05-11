package kernel

import (
	"fmt"
	"os"
)

type KernelAccess struct {
	MemoryMaps []string
}

func AnalyzeProcess(pid int) KernelAccess {
	mapsPath := fmt.Sprintf("/proc/%d/maps", pid)
	if !fileReadable(mapsPath) {
		return KernelAccess{}
	}

	return KernelAccess{
		MemoryMaps: []string{mapsPath},
	}
}

func fileReadable(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	_ = file.Close()
	return true
}
