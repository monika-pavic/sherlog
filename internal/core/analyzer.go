package core

import (
	"fmt"
	"sync"
	"time"

	_ "embed"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/check"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/xorg"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/notifications"
)

const (
	keyloggerNotificationTitle   = "Potential Keylogger Found"
	keyloggerNotificationMessage = "Please open the Sherlog TUI"
	highScoreThreshold           = 60
)

type Analyzer struct {
	candidateList      *[]candidates.ICandidate
	candidateMu        *sync.Mutex
	activeX11Windows   []int
	notificationServer *notifications.NotificationServer
}

func (this *Analyzer) analyze(candidate candidates.ICandidate, knownBinaryPaths []string) {
	score := scoreCandidate(candidate, knownBinaryPaths)
	if score >= highScoreThreshold {
		this.notifyCandidate(candidate)
		logger.AppLogger.Info(fmt.Sprintf("[ANALYZE] Found very sus process (%d)", candidate.GetPID()))
	}
}

func (this *Analyzer) BigAnalyze() {

	for true {
		if this.candidateList != nil && len(*this.candidateList) > 0 {
			activewindows, err := xorg.GetActiveX11Windows()
			if err != nil {
				logger.AppLogger.Error("", err)
			}
			this.activeX11Windows = activewindows
			this.candidateMu.Lock()

			logger.AppLogger.Info(fmt.Sprintf("[Analyze] Calculating scores for %d candidates", len(*this.candidateList)))
			knownBinaryPaths := collectKnownBinaryPaths(*this.candidateList)
			for _, candidate := range *this.candidateList {
				this.analyze(candidate, knownBinaryPaths)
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

func (this *Analyzer) notifyCandidate(candidate candidates.ICandidate) {
	if candidate.HasBeenNotified() {
		return
	}

	this.notificationServer.SendNotification(keyloggerNotificationTitle, keyloggerNotificationMessage, "")
	candidate.SetNotified()
}

