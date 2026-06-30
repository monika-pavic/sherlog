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

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
)

type FileInformation struct {
	OpenFiles []OpenFile

	clock func() time.Time
}

type OpenFile struct {
	Path   string
	Inode  uint64
	Access string
	life   LifeTime
}

type LifeTime struct {
	OpenedAt   time.Time
	ClosedAt   time.Time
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
		}
	}

	buf.WriteString("\nLifetimes:\n")
	if len(fi.OpenFiles) == 0 {
		buf.WriteString("  (none)\n")
	} else {
		for path, lt := range helpers.Map(fi.OpenFiles, func(of OpenFile) LifeTime { return of.life }) {
			buf.WriteString(fmt.Sprintf("  %s:\n", path))
			buf.WriteString(fmt.Sprintf("    Opened At:    %s\n", lt.OpenedAt.Format(time.RFC3339)))
			if lt.ClosedAt != nil {
				buf.WriteString(fmt.Sprintf("    Closed At:    %s\n", lt.ClosedAt.Format(time.RFC3339)))
			} else {
				buf.WriteString("    Closed At:    (still open)\n")
			}
			buf.WriteString(fmt.Sprintf("    Last Seen At: %s\n", lt.LastSeenAt.Format(time.RFC3339)))
			buf.WriteString(fmt.Sprintf("    Active:       %v\n", lt.Active))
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

	fileInfo := FileInformation{
		OpenFiles: openfiles,
	}
	fileInfo.clock = time.Now

	fileInfo.updateLifetime()

	return fileInfo, nil
}

func (fi *FileInformation) updateLifetime() []OpenFile {
	now := fi.clock()
	if fi.OpenFiles == nil {
		fi.OpenFiles = make(map[string]LifeTime)
	}

	activeKeys := make(map[string]struct{}, len(fi.OpenFiles))

	for i := range fi.OpenFiles {
		current := &fi.OpenFiles[i]
		key := current.Path
		activeKeys[key] = struct{}{}

		prior, ok := helpers.Map(fi.OpenFiles, func(of )  {}
		if !ok || prior.ClosedAt != nil || !prior.Active {
			prior.OpenedAt = now
			prior.ClosedAt = nil
		}

		prior.LastSeenAt = now
		prior.Active = true
		fi.lifetimes[key] = prior
	}

	for key, prior := range fi.lifetimes {
		if _, ok := activeKeys[key]; ok {
			continue
		}
		if !prior.Active {
			continue
		}

		closedAt := now
		prior.Active = false
		prior.ClosedAt = &closedAt
		prior.LastSeenAt = now
		fi.lifetimes[key] = prior
	}

	return fi.OpenFiles
}

// func (fi *FileInformation) earliestOpenedAt(observed []OpenFile) time.Time {
// 	var earliest time.Time
// 	for _, lifetime := range observed {
// 		if lifetime == nil {
// 			continue
// 		}
// 		for _, file := range observed {
// 			key := lifetimeKey(file.Path)
// 			state, ok := fi.lifetimes[key]
// 			if ok && (earliest.IsZero() || state.OpenedAt.Before(earliest)) {
// 				earliest = state.OpenedAt
// 			}
// 		}
// 	}
// 	return earliest
// }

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
