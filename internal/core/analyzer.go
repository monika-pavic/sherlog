package core

import (
	"fmt"
	"sync"
	"time"

	_ "embed"

	"github.com/gen2brain/beeep"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/check"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type Analyzer struct {
	candidateList *[]candidates.ICandidate
	candidateMu   *sync.Mutex
}

func (this *Analyzer) analyze(candidate candidates.ICandidate) {
	score := 0
	logger.AppLogger.Debug(fmt.Sprintf("[Analyze] Calculating Score for: %d(%s)\n", candidate.GetPID(), candidate.GetType()))
	if check.NetworkCheck(candidate) {
		score += 80
	}
	if check.WriteAccessCheck(candidate) {
		score += 20
	}
	if check.LongTimeInputEventCheck(candidate) {
		score += 30
	}
	if score >= 70 {
		logger.AppLogger.Info(fmt.Sprintf("[ANALYZE] Found very sus process (%d)", candidate.GetPID()))
	}
}

func (this *Analyzer) BigAnalyze() {
	logger.AppLogger.Info("[Analyze] Start Routine")

	ShowNotification("ich bin title", "ich erkläre was falsch ist", "/usr/share/icons/Yaru/32x32/status/dialog-warning.png")

	for true {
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

func ShowNotification(title string, message string, icon any) error {
	beeep.AppName = "sherlog"

	return beeep.Alert(
		title,
		message,
		icon,
	)
}

// example how to call ShowNotification, vary text according to "scroe" or warning level (low - high - medium)
func main() {
	var isActive = true

	if isActive {
		_ = ShowNotification(
			"Warning",
			"Process is sus!",
			"/usr/share/icons/Yaru/32x32/status/dialog-warning.png", // warning icon, doesnt work lol
		)
	}
}
