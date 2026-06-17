package kernel

import (
	"sync"
	"time"
	"fmt"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/kernel/ebpf"
)

type InspectorAggregator struct {
	mu            sync.RWMutex
	candidateList *[]candidates.ICandidate
}

func NewInspector() *InspectorAggregator {
	return &InspectorAggregator{
		mu:            sync.RWMutex{},
		candidateList: &[]candidates.ICandidate{},
	}
}

func contains(slice []candidates.ICandidate, x candidates.ICandidate) bool {
	if x == nil {
		return false
	}
	for _, v := range slice {
		if v == nil {
			continue
		}
		if v.GetPID() == x.GetPID() && v.GetType() == x.GetType() {
			return true
		}
	}
	return false
}

func (this *InspectorAggregator) BigInspect() {
	logger.AppLogger.Info("[SCAN] Start Routine")
	

	eventChannel := make(chan ebpf.NotifierResult, 100)
	ebpf.HookKeyboardNotifier(eventChannel)

	ticker := time.NewTicker(17 * time.Second)
	defer ticker.Stop()

	for {
		select {

		
		case event, ok := <-eventChannel:
			if !ok {
				logger.AppLogger.Info("[INSPECTOR] Channel closed")
				return
			}

			candidate := &candidates.KernelCandidate{
				PID:        int(event.Pid),
				ModuleName: event.Modulname,
				Timestamp:  event.Timestamp,
			}

			this.mu.Lock()
			if !contains(*this.candidateList, candidate) {
				logger.AppLogger.Info("[INSPECTOR] Search new candidate")
				*this.candidateList = append(*this.candidateList, candidate)
				this.mu.Unlock()
				logger.AppLogger.Info(fmt.Sprintf("  Module: %s", event.Modulname))
				logger.AppLogger.Info(fmt.Sprintf("  PID:    %d", event.Pid))
				logger.AppLogger.Info(fmt.Sprintf("  Time:  %s", time.Unix(int64(event.Timestamp), 0).Format(time.RFC3339)))
			} else {
				this.mu.Unlock()
			}

		// Phase 2: Ticker for already loaded modules
		case <-ticker.C:
			logger.AppLogger.Info("[INSPECTOR] Scanning...")

			
		}
	}
}