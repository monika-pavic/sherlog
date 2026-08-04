package files

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type FileInformation struct {
	OpenFiles []OpenFile
}

type OpenFile struct {
	Path     string
	Inode    uint64
	Access   string
	OpenedAt time.Time
}

func (fi *FileInformation) ToString() string {
	var buf strings.Builder

	buf.WriteString("=== File Information ===\n")

	buf.WriteString("\nOpen Files:\n")
	if len(fi.OpenFiles) == 0 {
		buf.WriteString("  (none)\n")
	} else {
		buf.WriteString(fmt.Sprintf("  %-15s %s\n", "Inode", "Path"))
		buf.WriteString("  ")
		buf.WriteString(strings.Repeat("-", 100))
		buf.WriteByte('\n')

		for _, file := range fi.OpenFiles {
			buf.WriteString(fmt.Sprintf("  %-15d %s\n", file.Inode, file.Path))
		}
	}

	buf.WriteString("\n")
	return buf.String()
}

func GetOpenFileInformation(pid int) (FileInformation, error) {
	openfiles, err := getOpenFilesWrite(pid)

	if err != nil {
		return FileInformation{}, err
	}

	return FileInformation{
		OpenFiles: openfiles,
	}, nil

}

func getOpenFilesWrite(pid int) ([]OpenFile, error) {
	var result []OpenFile

	seen := make(map[string]bool)

	fdDir := fmt.Sprintf("/proc/%d/fd", pid)

	fds, err := os.ReadDir(fdDir)
	if err != nil {
		return nil, err
	}
	// inner loop that goes through every fd (file)
	for _, file := range fds {
		fdPath := filepath.Join(fdDir, file.Name())

		// check if fd is "real" file or just symlink
		target, err := os.Readlink(fdPath)
		if err != nil {
			continue
		}
		// ignore /dev/iput/eventx
		//if strings.HasPrefix(target, "/dev/input/event") {
		//	continue
		//}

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
		if !isWrite(flags) {
			continue
		}

		//check for duplicates and skip them
		if seen[target] {
			continue
		}
		var st syscall.Stat_t
		if err := syscall.Stat(fdPath, &st); err != nil {
			continue
		}

		result = append(result, OpenFile{
			Path:   target,
			Inode:  st.Ino,
			Access: "write",
		})

		seen[target] = true
	}

	return result, nil
}

func readFlags(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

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

// getOpenFilesWrite:
// enweder Fehler wirs geliefert und weitergegeben -> Unit test
// oder Daten werden gelifert -> Struct wird gebaut
