package files

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type ProcessFiles struct {
	EventFiles []string `json:"eventFiles"`
}

func newProcessFiles() ProcessFiles {
	eventFiles := make([]string, 0)
	return ProcessFiles{
		EventFiles: eventFiles,
	}
}

func GetOpenFilesWrite(pid int) (ProcessFiles, error) {
	processFiles := newProcessFiles()

	var result []string
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)

	fds, err := os.ReadDir(fdDir)
	if err != nil {
		return ProcessFiles{}, err
	}
	// inner loop that goes through every fd (file)
	for _, file := range fds {
		fdPath := filepath.Join(fdDir, file.Name())

		// check if fd is "real" file or just symlink:
		target, err := os.Readlink(fdPath)
		if err != nil {
			continue
		}
		// ignore /dev/iput/eventx
		if strings.HasPrefix(target, "/dev/input/event") {
			continue
		}

		if !strings.HasPrefix(target, "/") {
			continue
		}

		// read fdinfo
		fdinfoPath := fmt.Sprintf("/proc/%d/fdinfo/%s", pid, file.Name())

		flags, err := readFlags(fdinfoPath)
		if err != nil {
			continue
		}
		// check write rights
		if isWrite(flags) {
			result = append(result, target)
		}
	}

	processFiles.EventFiles = result
	return processFiles, nil
}

func readFlags(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "flags:") {
			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}

			// flags are octal, parse correctly
			val, err := strconv.ParseInt(parts[1], 8, 64)
			if err != nil {
				return 0, err
			}

			return int(val), nil
		}
	}

	return 0, fmt.Errorf("no flags found")

}

func isWrite(flags int) bool {
	const (
		O_WRONLY = 1
		O_RDWR   = 2
	)
	return flags&O_WRONLY != 0 || flags&O_RDWR != 0
}
