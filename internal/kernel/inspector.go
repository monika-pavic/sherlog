package kernel

import (
	"fmt"
	"log"
	"sync"
	"time"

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

func (this *InspectorAggregator) BigInspect(wg *sync.WaitGroup) {
	fmt.Println("Starting BigInspect...")
	defer wg.Done()

	eventChannel := make(chan ebpf.NotifierResult, 100)
	go ebpf.HookKeyboardNotifier(eventChannel)

	ticker := time.NewTicker(17 * time.Second)
	defer ticker.Stop()

	for {
		select {

		
		case event, ok := <-eventChannel:
			if !ok {
				log.Println("[Inspector] Channel geschlossen")
				return
			}

			candidate := &candidates.KernelCandidate{
				PID:        int(event.Pid),
				ModuleName: event.Modulname,
				Timestamp:  event.Timestamp,
			}

			this.mu.Lock()
			if !contains(*this.candidateList, candidate) {
				*this.candidateList = append(*this.candidateList, candidate)
				this.mu.Unlock()
				fmt.Printf("KEYBOARD NOTIFIER DETECTED\n")
				fmt.Printf("  Module: %s\n", event.Modulname)
				fmt.Printf("  PID:    %d\n", event.Pid)
			} else {
				this.mu.Unlock()
			}

		// Phase 2: Ticker for already loaded modules
		case <-ticker.C:
			log.Println("Scanning :)")
			
		}
	}
}