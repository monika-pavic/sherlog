package core

import (
	"fmt"
	"log"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners"
)

type Aggregator struct {
	scannerList   []scanners.IScanner
	candidateList []candidates.ICandidate
	mu            sync.RWMutex
}

func (this *Aggregator) addScanner(scanner scanners.IScanner) {
	this.scannerList = append(this.scannerList, scanner)
}

func contains(slice []candidates.ICandidate, x candidates.ICandidate) bool {

	for _, v := range slice {
		if v.GetPID() == x.GetPID() && v.GetType() == x.GetType() {
			return true
		}
	}
	return false
}

func (this *Aggregator) checkForNewResults(results []candidates.ICandidate) []candidates.ICandidate {
	if this.candidateList == nil {
		return results
	}
	results_to_return := make([]candidates.ICandidate, 1)
	for _, r := range results {
		this.mu.RLock()
		if !contains(this.candidateList, r) {
			results_to_return = append(results_to_return, r)
		}
		this.mu.RUnlock()

	}
	return results_to_return
}

func (this *Aggregator) BigScan(wg *sync.WaitGroup) {
	fmt.Println("Start Scan-Routine")
	defer wg.Done()

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for true {
		for range ticker.C {
			fmt.Printf("Scanning...(%s)\n", ticker)
			for _, sc := range this.scannerList {
				res, err := sc.Scan()
				if err != nil {
					log.Println("Error running scanner:", err)
					continue
				}
				log.Printf("Scanner found %d candidates", len(res))

				newResults := this.checkForNewResults(res)
				this.mu.Lock()
				this.candidateList = append(this.candidateList, newResults...)
				this.mu.Unlock()
			}
		}
	}
}
