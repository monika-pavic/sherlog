package core

import (
	"fmt"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helper"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners"
	graphicalinput "gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/graphical_input"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
)

type Aggregator struct {
	scannerList   []scanners.IScanner
	candidateList *[]candidates.ICandidate
	candidateMu   *sync.RWMutex
}

type ScannerType string

const (
	InputEventType ScannerType = "devInput"
	TestType       ScannerType = "testType"
	GraphicalType  ScannerType = "graphical"
	KernelType     ScannerType = "kernel"
)

func (this *Aggregator) AddScanner(scannerType ScannerType) error {
	var createdScanner scanners.IScanner
	switch scannerType {
	case InputEventType:
		sc, _ := input_events.NewInputEventScanner("/dev/input/")
		createdScanner = sc
	case GraphicalType:
		createdScanner = graphicalinput.NewGraphicalScanner()
	default:
		return fmt.Errorf("[SCAN] no implementation for scanner type: %s", scannerType)
	}
	this.scannerList = append(this.scannerList, createdScanner)
	return nil
}

func (this *Aggregator) BigScan() {
	logger.AppLogger.Info("[SCAN] Start Routine")

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for true {
		logger.AppLogger.Info("[SCAN] Search new candidates...\n")
		for _, sc := range this.scannerList {
			logger.AppLogger.Debug(fmt.Sprintf("[SCAN] Scan %s starting", sc.GetType()))
			res, err := sc.Scan()
			if err != nil {
				msg := fmt.Sprintf("[SCAN] Error running scanner: %s", sc.GetType())
				logger.AppLogger.Error(msg, err)
				continue
			}

			newCandidates := this.checkForNewCandidates(res)
			if len(newCandidates) > 0 {
				logger.AppLogger.Info(fmt.Sprintf("[SCAN] %s found %d new candidates: %v", sc.GetType(), len(newCandidates), helper.Map(newCandidates, func(can candidates.ICandidate) int { return can.GetPID() })))
				for _, newCan := range newCandidates {
					newCan.Collect()
				}
				this.candidateMu.Lock()
				*this.candidateList = append(*this.candidateList, newCandidates...)
				this.candidateMu.Unlock()
			}
		}
		time.Sleep(5 * time.Second)
	}

}
func (this *Aggregator) checkForNewCandidates(Candidates []candidates.ICandidate) []candidates.ICandidate {
	if this.candidateList == nil {
		return Candidates
	}
	candidatesToReturn := make([]candidates.ICandidate, 0, len(Candidates))
	for _, r := range Candidates {
		if r == nil {
			continue
		}
		this.candidateMu.RLock()
		if !helper.Contains(*this.candidateList, func(can candidates.ICandidate) bool {
			return can.GetPID() == r.GetPID() && can.GetType() == r.GetType()
		}) {
			candidatesToReturn = append(candidatesToReturn, r)
		}
		this.candidateMu.RUnlock()

	}
	return candidatesToReturn
}
