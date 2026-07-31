package core

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/detectionSignals"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

func logFindings(findings []detectionSignals.Finding) {
	for _, finding := range findings {
		logger.AppLogger.Debug("[Analyze] " + finding.Name + " -> " + finding.Target)
	}
}

func scoreCandidate(findings []detectionSignals.Finding) int {
	score := 0
	for _, finding := range findings {
		score += scoreFinding(finding.Name)
	}
	return score
}

func scoreFinding(name string) int {
	switch name {
	case "Network access":
		return 80
	case "Write access":
		return 20
	case "Long-lived input access":
		return 30
	default:
		return 0
	}
}
