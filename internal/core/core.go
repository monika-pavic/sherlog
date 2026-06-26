package core

import (
	"log"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/notifications"
)

func RunSherlog() {

	nf := notifications.NewNotificationServer()
	if err := nf.Start(); err != nil {
		panic(err)
	}

	nf.SendNotification("test", "test", "test")
	//ShowNotification("test", "test_msg", "/usr/share/icons/Yaru/32x32/status/dialog-warning.png")

	cfg := logger.LoadLoggerConfig()

	if err := logger.Init(cfg); err != nil {
		log.Fatal(err)
	}

	logger.AppLogger.Info("Application started")

	candidates_list := make([]candidates.ICandidate, 0)
	var candidateMu sync.Mutex

	aggregator := Aggregator{candidateList: &candidates_list, candidateMu: &candidateMu}

	requestedScannerTypes := []ScannerType{InputEventType}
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

	select {}
}
