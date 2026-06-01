package core

import (
	"log"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/types"
)

type Scheduler struct {
	resultList     []types.Result
	result_channel <-chan types.Result
}

func newScheduler(result_channel <-chan types.Result) *Scheduler {
	return &Scheduler{
		resultList:     make([]types.Result, 0),
		result_channel: result_channel,
	}
}

func (this *Scheduler) updateResults(wg sync.WaitGroup) {
	wg.Add(1)
	for true {
		newResult := <-this.result_channel
		this.resultList = append(this.resultList, newResult)

		log.Printf("Scheduler <- %d", newResult)
	}
	wg.Done()
}
