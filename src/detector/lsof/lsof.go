package lsof

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// StringChecker is used to check if a resolved path matches. The callback MUST
// be thread-safe.
type StringChecker func(path string) bool

// ChunkSize is the number of files to scan sequentially per worker. It is also
// the threshold before workers are utilized.
//
// 5 has been found to be the sweet spot.
const ChunkSize = 5

// NumWorkers is the number of workers to distribute scanning to.
var NumWorkers = runtime.GOMAXPROCS(-1)


func ListEvents(dir string) []string {
	files, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal(err)
	}

	var eventList []string
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		if strings.HasPrefix(file.Name(), "event"){
			absPath, err := filepath.Abs(filepath.Join(dir, file.Name()))
			if err != nil {
				log.Printf("warning: could not resolve %s: %v", file.Name(), err)
				continue
			}
			eventList = append(eventList, absPath)
		}
	}
	return eventList
}


// Scan scans the global /proc/:pid/fd and returns PIDs that are reading files.
// The files are checked using the given StringChecker callback, which must be
// thread-safe.
func Scan(chkFn StringChecker) (map[int][]string, error) {
	pidList, err := quickListDir("/proc")
	if err != nil {
		return nil, errors.New("Failed to read /proc/")
	}

	var results = map[int][]string{}

	if NumWorkers < 2 || len(pidList) < ChunkSize {
		tryReadFdDir(pidList, chkFn, results, nil)

	} else {
		// Try and distribute the load across workers.
		var mutex sync.Mutex
		var job = make(chan []string, NumWorkers) // channel of pidLists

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

		var end = ChunkSize

		for i := 0; i < len(pidList); {
			job <- pidList[i:end]

			i = end

			if end += ChunkSize; end > len(pidList) {
				end = len(pidList)
			}
		}

		close(job)
		group.Wait()
	}

	return results, nil
}

func tryReadFdDir(pidList []string, fn StringChecker, res map[int][]string, mu *sync.Mutex) {
	for _, pid := range pidList {
		p, err := strconv.Atoi(pid)
		if err != nil {
			continue
		}

		readFdDir("/proc/"+pid+"/fd", p, fn, res, mu)
	}
}

func readFdDir(fdDir string, pid int, fn StringChecker, res map[int][]string, mu *sync.Mutex) {
	symList, err := quickListDir(fdDir)
	if err != nil {
		return
	}

	for _, fd := range symList {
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

func quickListDir(dirPath string) ([]string, error) {
	f, err := os.Open(dirPath)
	if err != nil {
		return nil, errors.New("failed to list dir")
	}
	defer f.Close()

	return f.Readdirnames(-1)
}
