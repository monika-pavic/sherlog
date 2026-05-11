package files

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type FileDescriptor struct {
	Target string
	Mode   string
}

type FileAccess struct {
	OpenFiles      []FileDescriptor
	ReadFiles      []string
	WriteFiles     []string
	SensitiveFiles []string
	DisplayHandles []string
	AudioHandles   []string
	CameraHandles  []string
	TTYHandles     []string
}

func AnalyzeProcess(pid int) FileAccess {
	descriptors := readFileDescriptors(pid)
	access := FileAccess{
		OpenFiles: descriptors,
	}

	for _, descriptor := range descriptors {
		target := descriptor.Target
		switch {
		case isDisplayHandle(target):
			access.DisplayHandles = append(access.DisplayHandles, target)
		case strings.HasPrefix(target, "/dev/snd") || strings.HasPrefix(target, "/dev/audio"):
			access.AudioHandles = append(access.AudioHandles, target)
		case strings.HasPrefix(target, "/dev/video"):
			access.CameraHandles = append(access.CameraHandles, target)
		case strings.HasPrefix(target, "/dev/tty") || strings.HasPrefix(target, "/dev/pts"):
			access.TTYHandles = append(access.TTYHandles, target)
		case isSensitivePath(target):
			access.SensitiveFiles = append(access.SensitiveFiles, target)
		}

		if strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "/dev/input/event") {
			access.ReadFiles = append(access.ReadFiles, target)
			if descriptor.Mode == "write" || descriptor.Mode == "read/write" {
				access.WriteFiles = append(access.WriteFiles, target)
			}
		}
	}

	access.ReadFiles = compactStrings(access.ReadFiles)
	access.WriteFiles = compactStrings(access.WriteFiles)
	access.SensitiveFiles = compactStrings(access.SensitiveFiles)
	access.DisplayHandles = compactStrings(access.DisplayHandles)
	access.AudioHandles = compactStrings(access.AudioHandles)
	access.CameraHandles = compactStrings(access.CameraHandles)
	access.TTYHandles = compactStrings(access.TTYHandles)
	return access
}

func GetOpenFilesWrite(pids []int) ([]string, error) {
	var result []string
	for _, pid := range pids {
		result = append(result, AnalyzeProcess(pid).WriteFiles...)
	}
	return compactStrings(result), nil
}

func readFileDescriptors(pid int) []FileDescriptor {
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return nil
	}

	result := make([]FileDescriptor, 0, len(entries))
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join(fdDir, entry.Name()))
		if err != nil {
			continue
		}
		target = strings.TrimSuffix(target, " (deleted)")
		if !strings.HasPrefix(target, "/") {
			continue
		}

		result = append(result, FileDescriptor{
			Target: target,
			Mode:   fdMode(pid, entry.Name()),
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Target < result[j].Target
	})
	return result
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
		if !strings.HasPrefix(line, "flags:") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		value, err := strconv.ParseInt(parts[1], 8, 64)
		if err != nil {
			return 0, err
		}
		return int(value), nil
	}

	return 0, fmt.Errorf("no flags found")
}

func fdMode(pid int, fd string) string {
	flags, err := readFlags(fmt.Sprintf("/proc/%d/fdinfo/%s", pid, fd))
	if err != nil {
		return "read"
	}

	const (
		oAccmode = 3
		oWronly  = 1
		oRdwr    = 2
	)

	switch flags & oAccmode {
	case oWronly:
		return "write"
	case oRdwr:
		return "read/write"
	default:
		return "read"
	}
}

func isDisplayHandle(target string) bool {
	return strings.Contains(target, "/tmp/.X11-unix") || strings.Contains(target, "wayland-")
}

func isSensitivePath(path string) bool {
	p := strings.ToLower(path)
	sensitiveParts := []string{
		"/.ssh/",
		"/.gnupg/",
		"/keyring",
		"/secrets",
		"/password",
		"/cookies",
		"/login data",
		"/firefox/",
		"/chromium/",
		"/google-chrome/",
	}
	for _, part := range sensitiveParts {
		if strings.Contains(p, part) {
			return true
		}
	}
	return false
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
