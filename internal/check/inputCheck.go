package check

import (
	"path/filepath"
	"strings"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

const longInputEventThreshold = 30 * time.Minute
const shortInputEventThreshold = 15 * time.Second

func NetworkCheck(candidate candidates.ICandidate) bool {
	return len(candidate.GetNetworkInformation().NetworkConnections) != 0
}

func WriteAccessCheck(candidate candidates.ICandidate) bool {
	for _, openFile := range candidate.GetOpenFileInformation().OpenFiles {
		if openFile.Access == "write" || openFile.Access == "" {
			return true
		}
	}
	return false
}

func LongTimeInputEventCheck(candidate candidates.ICandidate) bool {
	duration, hasActiveInputEventDuration := activeInputEventDuration(candidate)
	return hasActiveInputEventDuration && duration > longInputEventThreshold
}

func ShortTimeInputEventCheck(candidate candidates.ICandidate) bool {
	duration, hasActiveInputEventDuration := activeInputEventDuration(candidate)
	return hasActiveInputEventDuration && duration <= shortInputEventThreshold
}

func activeInputEventDuration(candidate candidates.ICandidate) (time.Duration, bool) {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
		return 0, false
	}

	reference := time.Now()
	if reference.Before(inputCandidate.OpenedAt) {
		return 0, false
	}

	return reference.Sub(inputCandidate.OpenedAt), true
}

func BurstWriteAfterInputStartCheck(candidate candidates.ICandidate) bool {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
		return false
	}

	for _, openFile := range candidate.GetOpenFileInformation().OpenFiles {
		if openFile.Access == "write"  && openFile.OpenedAt.After(inputCandidate.OpenedAt) {
			return true
		}
	}
	return false
}

func PersistentConnectionCheck(candidate candidates.ICandidate) bool {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
		return false
	}
	for _, conn := range candidate.GetNetworkInformation().NetworkConnections {
		if conn.EstablishedAt.After(inputCandidate.OpenedAt) {
			return true
		}
	}
	return false
}

func EstablishedAt(candidate candidates.ICandidate) (time.Time, bool) {
	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
		return time.Time{}, false
	}

	earliestEstablished := time.Time{}
	found := false // Tracker, ob wir überhaupt eine gültige Verbindung gefunden haben

	for _, conn := range candidate.GetNetworkInformation().NetworkConnections {
		if conn.EstablishedAt.After(inputCandidate.OpenedAt) {
			if earliestEstablished.IsZero() || conn.EstablishedAt.Before(earliestEstablished) {
				earliestEstablished = conn.EstablishedAt
				found = true
			}
		}
	}


	return earliestEstablished, found
}

// func SensitivePathWriteCheck(candidate candidates.ICandidate) bool {
// 	inputCandidate, isInputEventCandidate := candidate.(*candidates.InputEventCandidate)
// 	if !isInputEventCandidate || inputCandidate.OpenedAt.IsZero() || inputCandidate.ClosedAt != nil {
// 		return false
// 	}

// 	for _, openFile := range candidate.GetOpenFileInformation().OpenFiles {
// 		if (openFile.Access == "write" || openFile.Access == "") && isSensitivePath(openFile.Path) && openFile.OpenedAt.After(inputCandidate.OpenedAt) {
// 			return true
// 		}
// 	}
// 	return false
// }



// // defaultSensitivePaths lists well-known sensitive files and directories.
// // Files are specified as exact paths, directories end with a trailing '/'.
// var defaultSensitivePaths = []string{
// 	"/etc/passwd",
// 	"/etc/shadow",
// 	"/etc/hosts",
// 	"/etc/hostname",
// 	"/etc/resolv.conf",
// 	// any file under /etc/ssh/ is sensitive
// 	"/etc/ssh/",
// }

// // internal lookups derived from defaultSensitivePaths for fast checks.
// var (
// 	sensitiveFilesMap map[string]struct{}
// 	sensitiveDirs      []string // cleaned dir prefixes (with trailing separator)
// )

// // init prepares fast-lookup structures. Keeps file vs directory semantics clear.
// func init() {
// 	sensitiveFilesMap = make(map[string]struct{}, len(defaultSensitivePaths))
// 	for _, p := range defaultSensitivePaths {
// 		if strings.HasSuffix(p, "/") {
// 			// Keep directory prefixes normalized and with trailing separator
// 			dir := filepath.Clean(p) + string(filepath.Separator)
// 			sensitiveDirs = append(sensitiveDirs, dir)
// 			continue
// 		}
// 		sensitiveFilesMap[filepath.Clean(p)] = struct{}{}
// 	}
// }

// // normalizePath tries to return a stable, absolute path for comparisons.
// // It prefers absolute + symlink-resolved paths, falling back to cleaned input.
// func normalizePath(p string) string {
// 	if p == "" {
// 		return ""
// 	}
// 	// prefer Abs, but if it fails use Clean
// 	if abs, err := filepath.Abs(p); err == nil {
// 		p = abs
// 	} else {
// 		p = filepath.Clean(p)
// 	}
// 	// resolve symlinks when possible to avoid bypass via symlink
// 	if eval, err := filepath.EvalSymlinks(p); err == nil {
// 		p = eval
// 	}
// 	return p
// }

// // isSensitivePath returns true when the given path refers to a known sensitive
// // file or resides under a sensitive directory. The check normalizes the path
// // and then tests for exact file matches and directory prefixes.
// func isSensitivePath(path string) bool {
// 	p := normalizePath(path)
// 	if p == "" {
// 		return false
// 	}

// 	// exact file match
// 	if _, ok := sensitiveFilesMap[p]; ok {
// 		return true
// 	}

// 	// directory prefix match
// 	for _, dir := range sensitiveDirs {
// 		if strings.HasPrefix(p, dir) {
// 			return true
// 		}
// 	}
// 	return false
// }