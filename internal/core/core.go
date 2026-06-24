package core

import (
	"log"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	//"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/kernel"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/kernel/ebpf"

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
	//go aggregator.BigScan()

	// collector := Collector{candidateList: &candidates_list, candidateMu: &candidateMu}
	// //go collector.BigCollect()

	// analyzer := Analyzer{candidateList: &candidates_list, candidateMu: &candidateMu}
	// go analyzer.BigAnalyze()

	// inspector := kernel.NewInspector()
	// go inspector.BigInspect()
	result, err := ebpf.HookKeyboardNotifier()
	if err != nil {
		logger.AppLogger.Error(err.Error())
	}
	log.Printf("timestamp=%d pid=%d module=%s", result.Timestamp, result.Pid, result.Module)

	// Keep the main function running indefinitely
	select {}
}
