package core

import (
	"log"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/types"
)

func RunSherlog() {
	log.Println("Starting Sherlog...")

	// Initialize the scanners.
	var scannersList []scanners.Scanner[types.EventFilesResult]

	if sc, err := input_events.NewInputEventScanner("/dev/input"); err != nil {
		log.Println("Failed to create /dev/input scanner:", err)
	} else {
		scannersList = append(scannersList, sc)
	}

	var allResults []types.EventFilesResult
	for _, sc := range scannersList {
		res, err := sc.Scan()
		if err != nil {
			log.Println("Error running input event scanner:", err)
			continue
		}
		log.Printf("Input event scanner found %d candidates", len(res))
		allResults = append(allResults, res...)
	}

	for _, result := range allResults {
		log.Printf("Input event result: pid=%d files=%v", result.PID, result.EventFiles)
	}
}
