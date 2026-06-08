package core

import (
	"fmt"
	"log"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/kernel"
)

func RunSherlog() {
	log.Println("Starting Sherlog...")
	candidates_list := make([]candidates.ICandidate, 0)
	var wg sync.WaitGroup

	aggregator := Aggregator{candidateList: &candidates_list}

	inputScanner, err := scanners.CreateScanner(scanners.DevInput)
	if err != nil {
		fmt.Printf("PROBLEM IM LEBEN!")
	}
	graphicalScanner, err := scanners.CreateScanner(scanners.Graphical)
	if err != nil {
		fmt.Printf("PROBLEM IM LEBEN!")
	}
	
	aggregator.addScanner(inputScanner)
	aggregator.addScanner(graphicalScanner)
	



	fmt.Println("Start Scan-Routine")
	wg.Add(1)
	go aggregator.BigScan(&wg)
	
	analyzer := Analyzer{candidateList: &candidates_list}
	
	fmt.Println("Start Analyzer-Routine")
	wg.Add(1)
	go analyzer.BigAnalyse(&wg)

	inspector := kernel.NewInspector()
	fmt.Println("Start Inspector-Routine")
	wg.Add(1)
	go inspector.BigInspect(&wg)

	
	wg.Wait()
}
