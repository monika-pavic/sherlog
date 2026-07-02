package core

import (
	"fmt"
	"sync"
	"time"

	_ "embed"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/check"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/detectionSignals"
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
	for _, finding := range detectionSignals.ForCandidate(candidate) {
		logger.AppLogger.Info(fmt.Sprintf("[Analyze] %s -> %s", finding.Name, finding.Target))

	}
	if !candidate.HasBeenNotified(){
			this.notificationServer.SendNotification("Potential Keylogger Found", "Please open the Sherlog TUI", "")
			candidate.SetNotified()
	}
	if check.NetworkCheck(candidate) {
		score += 80
	}
	if check.WriteAccessCheck(candidate) {
		score += 20
	}
	if check.LongTimeInputEventCheck(candidate) {
		score += 30
	}
	// REMOVE THIS AFTER DEMO
	if score >= 60 {
		logger.AppLogger.Info(fmt.Sprintf("[ANALYZE] Found very sus process (%d)", candidate.GetPID()))
		// Only notify once per candidate check if nil or false
	}
}

func (this *Analyzer) BigAnalyze() {

	for true {
		if this.candidateList != nil && len(*this.candidateList) > 0 {
			this.candidateMu.Lock()

			logger.AppLogger.Info(fmt.Sprintf("[Analyze] Calculating scores for %d candidates", len(*this.candidateList)))
			for _, candidate := range *this.candidateList {
				this.analyze(candidate)
				if candidate.GetType() == candidates.Kernel {
					logger.AppLogger.Info(fmt.Sprintf("[Analyze] Kernel Candidate: %s", candidate.ToString()))
				}
			}
			this.candidateMu.Unlock()
		} else {
			logger.AppLogger.Info("[Analyze] Waiting for candidates")
		}
		time.Sleep(5 * time.Second)

	}

}
