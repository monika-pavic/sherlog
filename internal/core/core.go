package core

import (
	"log"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

func RunSherlog() {
	cfg := logger.LoadLoggerConfig()

	if err := logger.Init(cfg); err != nil {
		log.Fatal(err)
	}

	logger.AppLogger.Info("Application started")

	candidates_list := make([]candidates.ICandidate, 0)
	var candidateMu sync.Mutex

	aggregator := Aggregator{candidateList: &candidates_list, candidateMu: &candidateMu}

	requestedScannerTypes := []ScannerType{InputEventType, GraphicalType}
	for _, scannerType := range requestedScannerTypes {
		if err := aggregator.AddScanner(scannerType); err != nil {
			logger.AppLogger.Error("[CORE] Error creating and adding scanner to aggregator", err)
		}
	}
	go aggregator.BigScan()

	collector := Collector{candidateList: &candidates_list, candidateMu: &candidateMu}
	go collector.BigCollect()

	analyzer := Analyzer{candidateList: &candidates_list, candidateMu: &candidateMu}
	go analyzer.BigAnalyze()


	// Keep the main function running indefinitely
	// Keep the main function running indefinitely
	select {}
}
