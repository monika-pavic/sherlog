package input_events

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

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

// ListEvents returns all /dev/input event nodes found in the given directory.
func ListEvents(dir string) []string {
	files, err := os.ReadDir(dir)
	if err != nil {
		log.Printf("warning: could not read input dir %s: %v", dir, err)
		return nil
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
	if candidates == nil {
		return nil, nil
	}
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
