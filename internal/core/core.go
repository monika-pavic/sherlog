package core

import (
	"log"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
)

func RunSherlog() {
	log.Println("Starting Sherlog...")

	aggregator := newAggregator()

	aggregator.addInputScanner("/dev/input")

	results := aggregator.BigScan()

	for _, result := range results {
		openFiles, err := files.GetOpenFilesWrite(result.PID)

		if err != nil {
			log.Printf("Error getting open files for PID %d: %v", result.PID, err)
			continue
		}

		networkConnection, err := network.GetNetworkConnections(result.PID)

		if err != nil {
			log.Printf("Error getting network connection for PID %d: %v", result.PID, err)
			continue
		}

		candidate := newCandidate(
			psinfo.NewProcessInfo(int32(result.PID)),
			networkConnection,
			openFiles,
		)

		log.Printf("Input event result: pid=%d", candidate)
	}

}
