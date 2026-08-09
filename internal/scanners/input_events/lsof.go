package input_events

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
)

// StringChecker is used to check if a resolved path matches. The callback MUST
// be thread-safe.
type StringChecker func(path string) bool

// ChunkSize is the number of files to scan sequentially per worker. It is also
// the threshold before workers are utilized.
const ChunkSize = 5

// NumWorkers is the number of workers to distribute scanning to.
var NumWorkers = runtime.GOMAXPROCS(-1)

// relevance detection (ListRelevantEvents etc.) moved to relevant.go

// Scan scans the global /proc/:pid/fd and returns PIDs that are reading files.
// The files are checked using the given StringChecker callback, which must be
// thread-safe.
func ScanEventFiles(chkFn StringChecker) (map[int][]string, error) {
	// Read the process list once so the scan can work in chunks.
	pidList, err := quickListDir("/proc")
	if err != nil {
		return nil, errors.New("failed to read /proc")
	}

	results := map[int][]string{}

	// For small process lists, avoid goroutines and scan sequentially.
	if NumWorkers < 2 || len(pidList) < ChunkSize {
		tryReadFdDir(pidList, chkFn, results, nil)
	} else {
		// For larger scans, distribute chunks over worker goroutines.
		var mutex sync.Mutex
		job := make(chan []string, NumWorkers)

		group := sync.WaitGroup{}
		group.Add(NumWorkers)

		for i := 0; i < NumWorkers; i++ {
			go func() {
				for pidList := range job {
					tryReadFdDir(pidList, chkFn, results, &mutex)
				}
				group.Done()
			}()
		}

		end := ChunkSize
		for i := 0; i < len(pidList); {
			// Each job contains a small batch of PIDs to reduce scheduling overhead.
			job <- pidList[i:end]
			i = end

			end += ChunkSize
			if end > len(pidList) {
				end = len(pidList)
			}
		}

		close(job)
		group.Wait()
	}

	return results, nil
}

// tryReadFdDir converts PIDs from string form and scans each /proc/<pid>/fd directory.
func tryReadFdDir(pidList []string, fn StringChecker, res map[int][]string, mu *sync.Mutex) {
	for _, pid := range pidList {
		p, err := strconv.Atoi(pid)
		if err != nil {
			continue
		}

		readFdDir("/proc/"+pid+"/fd", p, fn, res, mu)
	}
}

// readFdDir checks every open file descriptor of one process and stores matches.
func readFdDir(fdDir string, pid int, fn StringChecker, res map[int][]string, mu *sync.Mutex) {
	symList, err := quickListDir(fdDir)
	if err != nil {
		return
	}

	for _, fd := range symList {
		// Resolve the symlink to the real target path behind the file descriptor.
		p, err := os.Readlink(filepath.Join(fdDir, fd))
		if err != nil {
			continue
		}

		if !fn(p) {
			continue
		}

		if mu != nil {
			mu.Lock()
			res[pid] = append(res[pid], p)
			mu.Unlock()
		} else {
			res[pid] = append(res[pid], p)
		}
	}
}

// quickListDir returns all entry names from a directory without loading full file info.
func quickListDir(dirPath string) ([]string, error) {
	f, err := os.Open(dirPath)
	if err != nil {
		return nil, errors.New("failed to list dir")
	}
	defer f.Close()

	return f.Readdirnames(-1)
}
