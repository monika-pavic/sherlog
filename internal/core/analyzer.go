package core

import (
	"fmt"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
	_"embed"
	//"github.com/gen2brain/beeep"
)

type Analyzer struct {
	candidateList *[]candidates.ICandidate
	candidateMu   *sync.RWMutex
}

func (this *Analyzer) analyze(candidate candidates.ICandidate) {
	logger.AppLogger.Debug(fmt.Sprintf("[Analyze] Calculating Score for: %s(%s)\n", candidate.GetPID(), candidate.GetType()))
}

func (this *Analyzer) BigAnalyze() {
	logger.AppLogger.Info("[Analyze] Start Routine")

	for true {
		if this.candidateList != nil && len(*this.candidateList) > 0 {
			this.candidateMu.RLock()
			logger.AppLogger.Info(fmt.Sprintf("[Analyze] Updating scores for %d candidates", len(*this.candidateList)))
			for _, candidate := range *this.candidateList {
				this.analyze(candidate)
			}
			this.candidateMu.RUnlock()
		} else {
			logger.AppLogger.Info("[Analyze] Waiting for candidates")
		}
		time.Sleep(5 * time.Second)
	}

	//beep.AppName = "Notification for suspicious process"

}

// func ShowNotification(title, message string) error {
// 	beeep.AppName = "sherlog"

// 	return beep.Alert(
// 		title, 
// 		message,
// 	)
// }

// ShowNotification("Warnung", "Verdächtiger Prozess entdeckt")
// }
