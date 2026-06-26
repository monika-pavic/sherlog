package core

import (
	"fmt"
	"sync"
	"time"

	_ "embed"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/check"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/notifications"
)

type Analyzer struct {
	candidateList      *[]candidates.ICandidate
	candidateMu        *sync.Mutex
	notificationServer *notifications.NotificationServer
}

func (this *Analyzer) analyze(candidate candidates.ICandidate) {
	score := 0
	logger.AppLogger.Debug(fmt.Sprintf("[Analyze] Calculating Score for: %s(%s)\n", candidate.GetPID(), candidate.GetType()))
	if check.NetworkCheck(candidate) {
		score += 80
	}
	if score > 70 {
		logger.AppLogger.Info(fmt.Sprintf("[ANALYZE] Found very sus process (%d)", candidate.GetPID()))
	}
}

func (this *Analyzer) BigAnalyze() {

	for {
		time.Sleep(1 * time.Second)

		this.notificationServer.SendNotification(
			"Test",
			"Process is sus!",
			"/usr/share/icons/Yaru/32x32/status/dialog-warning.png",
		)
		logger.AppLogger.Info("[Analyze] Start Routine")

		for {
			if this.candidateList != nil && len(*this.candidateList) > 0 {
				this.candidateMu.Lock()
				logger.AppLogger.Info(fmt.Sprintf("[Analyze] Calculating scores for %d candidates", len(*this.candidateList)))
				for _, candidate := range *this.candidateList {
					this.analyze(candidate)
				}
				this.candidateMu.Unlock()
			} else {
				logger.AppLogger.Info("[Analyze] Waiting for candidates")
			}
			time.Sleep(5 * time.Second)
		}

	}
}
