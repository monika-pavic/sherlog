package core

import (
	"fmt"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
)

type Analyzer struct {
	candidateList *[]candidates.ICandidate
	mu            sync.RWMutex
}

func (this *Analyzer) BigAnalyse(wg *sync.WaitGroup) {
	fmt.Println("Inside Analyzer-Routine")
	defer wg.Done()

	for true {
		fmt.Println(this.candidateList)
		if this.candidateList == nil {
			fmt.Println("Error: candidateList is nil")
		}
		this.mu.RLock()
		for _, can := range *this.candidateList {
			fmt.Printf("Analyzing...%s(%s)\n", can.GetPID(), can.GetType())
		}
		this.mu.RUnlock()
		time.Sleep(23 * time.Second)
	}
}
