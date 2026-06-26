package core

import (
	"log"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

func RunSherlog() {
	ShowNotification("test", "test_msg", "/usr/share/icons/Yaru/32x32/status/dialog-warning.png")
	cfg := logger.LoadLoggerConfig()

	if err := logger.Init(cfg); err != nil {
		log.Fatal(err)
	}

	logger.AppLogger.Info("Application started")

	candidates_list := make([]candidates.ICandidate, 0)
	var candidateMu sync.Mutex

	apiProvider := func() []candidates.ICandidate {
		candidateMu.Lock()
		defer candidateMu.Unlock()

		snapshot := make([]candidates.ICandidate, len(candidates_list))
		copy(snapshot, candidates_list)
		return snapshot
	}
	api.RegisterCandidateProvider(apiProvider)
	go api.ListenAndServe(api.DefaultSocketPath)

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

	analyzer := Analyzer{candidateList: &candidates_list, candidateMu: &candidateMu, tuiConnect: apiProvider}
	go analyzer.BigAnalyze()
	go func() {
		if err := api.ListenAndServe(api.DefaultSocketPath); err != nil {
			log.Fatal(err)
		}
	}()

	select {}
}
