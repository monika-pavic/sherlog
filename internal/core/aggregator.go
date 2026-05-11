package core

import (
	"log"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/types"
)

type Aggregator struct {
	scannerList []scanners.Scanner[types.Result]
	resultList  []types.Result
}

func newAggregator() *Aggregator {
	scannerList := make([]scanners.Scanner[types.Result], 0)
	resultList := make([]types.Result, 0)
	return &Aggregator{
		scannerList: scannerList,
		resultList:  resultList,
	}
}

func (this *Aggregator) addInputScanner(folderPath string) {
	if sc, err := input_events.NewInputEventScanner(folderPath); err != nil {
		log.Println("Failed to create /dev/input scanner:", err)
	} else {
		this.scannerList = append(this.scannerList, sc)
	}
}

func (this *Aggregator) BigScan() []types.Result {
	for _, sc := range this.scannerList {
		res, err := sc.Scan()
		if err != nil {
			log.Println("Error running scanner:", err)
			continue
		}
		log.Printf("Scanner found %d candidates", len(res))
		this.resultList = append(this.resultList, res...)
	}
	return this.resultList
}
