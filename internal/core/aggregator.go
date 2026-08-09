package core

import (
	"fmt"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners"
	graphicalinput "gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/graphical_input"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/kernel"
)

type Aggregator struct {
	scannerList   []scanners.IScanner
	candidateList *[]candidates.ICandidate
	candidateMu   *sync.Mutex
}

type ScannerType string

const (
	InputEventType ScannerType = "devInput"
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
	case KernelType:
		createdScanner = kernel.NewKernelScanner()
	default:
		return fmt.Errorf("[SCAN] no implementation for scanner type: %s", scannerType)
	}
	this.scannerList = append(this.scannerList, createdScanner)
	return nil
}

// Scans for new candidates and keeps already known input-event candidates in sync with the latest observations.
func (this *Aggregator) BigScan() {
	logger.AppLogger.Info("[SCAN] Start Routine")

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

			this.syncCandidatesWithScanResults(res)

			newCandidates := this.checkForNewCandidates(res)
			if len(newCandidates) > 0 {
				logger.AppLogger.Info(fmt.Sprintf("[SCAN] %s found %d new candidates: %v", sc.GetType(), len(newCandidates), helpers.Map(newCandidates, func(can candidates.ICandidate) int { return can.GetPID() })))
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

// Updates existing input-event candidates with the latest event files found by the scanner.
func (this *Aggregator) syncCandidatesWithScanResults(scanResults []candidates.ICandidate) {
	if this.candidateList == nil {
		return
	}

	this.candidateMu.Lock()
	defer this.candidateMu.Unlock()

	for _, scanCandidate := range scanResults {
		if scanCandidate == nil {
			continue
		}

		for _, existingCandidate := range *this.candidateList {
			if existingCandidate == nil {
				continue
			}
			if existingCandidate.GetPID() != scanCandidate.GetPID() || existingCandidate.GetType() != scanCandidate.GetType() {
				continue
			}

			if inputCandidate, isInputCandidate := existingCandidate.(*candidates.InputEventCandidate); isInputCandidate {
				if scanInputCandidate, scanIsInputCandidate := scanCandidate.(*candidates.InputEventCandidate); scanIsInputCandidate {
					inputCandidate.EventFiles = append(inputCandidate.EventFiles[:0], scanInputCandidate.EventFiles...)
				}
			}
			break
		}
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
		this.candidateMu.Lock()
		if !helpers.Contains(*this.candidateList, func(can candidates.ICandidate) bool {
			return can.GetIdentifier() == r.GetIdentifier() && can.GetType() == r.GetType()
		}) {
			candidatesToReturn = append(candidatesToReturn, r)
		}
		this.candidateMu.Unlock()

	}
	return candidatesToReturn
}
