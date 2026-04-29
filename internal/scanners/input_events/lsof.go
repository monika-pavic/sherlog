package input_events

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
const ChunkSize = 5

const (
	// evKeyTypeBit matches devices that report key events in /sys/class/input.
	evKeyTypeBit = uint(1)

	// Common keyboard capabilities used to separate real keyboards from other
	// EV_KEY devices such as mice, touchpads, and multimedia controls.
	key1Bit     = uint(2)
	key0Bit     = uint(11)
	keyEnterBit = uint(28)
	keyABit     = uint(30)
	keyZBit     = uint(44)
	keySpaceBit = uint(57)
)

// NumWorkers is the number of workers to distribute scanning to.
var NumWorkers = runtime.GOMAXPROCS(-1)

// ListEvents returns all /dev/input event nodes found in the given directory.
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
		if strings.HasPrefix(file.Name(), "event") {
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

// ListRelevantEvents filters the raw input events down to keyboard-like devices.
func ListRelevantEvents(inputDir string) ([]string, error) {
	candidates := ListEvents(inputDir)
	result := make([]string, 0, len(candidates))
	for _, path := range candidates {
		if isRelevantEvent(path) {
			result = append(result, path)
		}
	}
	return result, nil
}

// in fields, first comes the most significant bit.
// The helper checks whether the requested bit is set in the ev capability mask.
func hasEventTypeBit(evStr string, bit uint) bool {
	fields := strings.Fields(strings.TrimSpace(evStr))
	if len(fields) == 0 {
		return false
	}

	chunkIndex := int(bit / 64)
	bitIndex := bit % 64
	fieldIndex := len(fields) - 1 - chunkIndex
	if fieldIndex < 0 || fieldIndex >= len(fields) {
		return false
	}

	chunk, err := strconv.ParseUint(fields[fieldIndex], 16, 64)
	if err != nil {
		return false
	}

	return ((chunk >> bitIndex) & 1) == 1
}

// isRelevantEvent keeps only devices that are key-event capable and expose
// keyboard-style key codes in their capability mask
func isRelevantEvent(devPath string) bool {
	eventName := filepath.Base(devPath)
	evCapsPath := filepath.Join("/sys/class/input", eventName, "device/capabilities/ev")

	// First check if the device can emit key events at all.
	b, err := os.ReadFile(evCapsPath)
	if err != nil {
		return false
	}
	if !hasEventTypeBit(string(b), evKeyTypeBit) {
		return false
	}

	// Then inspect the key capability bitmask and require common keyboard codes.
	keyCapsPath := filepath.Join("/sys/class/input", eventName, "device/capabilities/key")
	keyBytes, err := os.ReadFile(keyCapsPath)
	if err != nil {
		return false
	}

	keyCaps := string(keyBytes)
	return hasEventTypeBit(keyCaps, keyABit) &&
		hasEventTypeBit(keyCaps, keyZBit) &&
		hasEventTypeBit(keyCaps, key1Bit) &&
		hasEventTypeBit(keyCaps, key0Bit) &&
		hasEventTypeBit(keyCaps, keyEnterBit) &&
		hasEventTypeBit(keyCaps, keySpaceBit)
}

// Scan scans the global /proc/:pid/fd and returns PIDs that are reading files.
// The files are checked using the given StringChecker callback, which must be
// thread-safe.
func Scan(chkFn StringChecker) (map[int][]string, error) {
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
