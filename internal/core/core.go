package core

import (
	"context"
	"log"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/config"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/notifications"
)

func RunSherlog(ctx context.Context) error {
	cfg := config.Get()
	if err := logger.Init(cfg.Logger); err != nil {
		log.Fatal(err)
	}

	nf := notifications.NewNotificationServer()
	if err := nf.Start(); err != nil {
		panic(err)
	}

	logger.AppLogger.Info("Application started")

	candidates_list := make([]candidates.ICandidate, 0)
	var candidateMu sync.Mutex

	test_kernelCandidate, _ := candidates.CreateCandidate(candidates.Kernel, 4321)
	test_kernelCandidate.SetKernelInformation("bluetooth", 676767, "lalal")
	candidates_list = append(candidates_list, test_kernelCandidate)

	apiProvider := func() ([]candidates.ICandidate, []int) {
		candidateMu.Lock()
		defer candidateMu.Unlock()

		snapshot := make([]candidates.ICandidate, len(candidates_list))
		copy(snapshot, candidates_list)

		// compute scores for snapshot
		knownPaths := collectKnownBinaryPaths(snapshot)
		scores := make([]int, len(snapshot))
		for i, c := range snapshot {
			scores[i] = scoreCandidate(c, knownPaths)
		}

		return snapshot, scores
	}
	api.RegisterCandidateProvider(apiProvider)

	aggregator := Aggregator{candidateList: &candidates_list, candidateMu: &candidateMu}

	requestedScannerTypes := []ScannerType{InputEventType, GraphicalType, KernelType}
	for _, scannerType := range requestedScannerTypes {
		if err := aggregator.AddScanner(scannerType); err != nil {
			logger.AppLogger.Error("[CORE] Error creating and adding scanner to aggregator", err)
		}
	}
	go aggregator.BigScan()

	collector := Collector{candidateList: &candidates_list, candidateMu: &candidateMu}
	go collector.BigCollect()

	analyzer := Analyzer{candidateList: &candidates_list, candidateMu: &candidateMu, notificationServer: nf}
	go analyzer.BigAnalyze()
	go func() {
		if err := api.ListenAndServe(api.DefaultSocketPath()); err != nil {
			log.Fatal(err)
		}
	}()

	// Keep the main function running indefinitely
	select {}
}
