package files

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
)

type FileInformation struct {
	OpenFiles []OpenFile
}

type OpenFile struct {
	Path   string
	Inode  uint64
	Access string
	Life   LifeTime
}

type LifeTime struct {
	OpenedAt time.Time
	ClosedAt *time.Time
}

func (fi *FileInformation) ToString() string {
	var buf strings.Builder

	buf.WriteString("=== File Information ===\n")

	buf.WriteString("\nOpen Files:\n")
	if len(fi.OpenFiles) == 0 {
		buf.WriteString("  (none)\n")
	} else {
		buf.WriteString(fmt.Sprintf("  %-15s %-10s %s\n", "Inode", "Access", "Path"))
		buf.WriteString("  " + strings.Repeat("-", 120) + "\n")

		for _, file := range fi.OpenFiles {
			buf.WriteString(fmt.Sprintf("  %-15d %-10s %s\n", file.Inode, file.Access, file.Path))
			buf.WriteString(fmt.Sprintf("    Opened At:  %s\n", file.Life.OpenedAt.Format(time.RFC3339)))
			if file.Life.ClosedAt != nil {
				buf.WriteString(fmt.Sprintf("    Closed At:  %s\n", file.Life.ClosedAt.Format(time.RFC3339)))
			} else {
				buf.WriteString(fmt.Sprintf("    Closed At:  (still open)\n"))
			}
		}
	}

	buf.WriteString("\n")
	return buf.String()
}

func GetUpdatedOpenFileInformation(pid int, old FileInformation) (FileInformation, error) {
	openfiles, err := getOpenFilesWrite(pid, old.OpenFiles)

	if err != nil {
		return FileInformation{}, err
	}

	fileInfo := FileInformation{
		OpenFiles: openfiles,
	}

	return fileInfo, nil
}

// func (fi *FileInformation) updateLifetime() {
// 	now := fi.clock()

// 	for i := range fi.OpenFiles {
// 		current := &fi.OpenFiles[i]

// 		prior := current.life
// 		if prior.ClosedAt != nil {
// 			current.life.OpenedAt = now
// 			current.life.ClosedAt = nil
// 		} else {
// 			current.life.OpenedAt = prior.OpenedAt
// 			current.life.ClosedAt = nil
// 		}
// 		fi.OpenFiles[i] = *current
// 	}

// 	for _, prior := range fi.OpenFiles {
// 		if prior.life.ClosedAt != nil {
// 			continue
// 		}

// 		closedAt := now
// 		prior.life.ClosedAt = &closedAt
// 	}
// }

func getOpenFilesWrite(pid int, seenFd []OpenFile) ([]OpenFile, error) {
	clock := time.Now
	var result []OpenFile

	seen := make(map[string]bool)
	seenPaths := helpers.Map(seenFd, func(of OpenFile) string { return of.Path })

	fdDir := fmt.Sprintf("/proc/%d/fd", pid)

	fds, err := os.ReadDir(fdDir)
	if err != nil {
		return nil, err
	}
	// inner loop that goes through every fd (file)
	for _, file := range fds {
		fdPath := filepath.Join(fdDir, file.Name())
		if slices.Contains(seenPaths, fdPath) {
			continue
		}

		// check if fd is "real" file or just symlink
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

		fd = append(result, OpenFile{
			Path:   target,
			Inode:  st.Ino,
			Access: "write",
			Life: LifeTime{
				OpenedAt: clock(),
				ClosedAt: nil,
			},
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
