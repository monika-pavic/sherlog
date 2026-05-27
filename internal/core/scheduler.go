package core

import (
	"log"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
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

func (this *Scheduler) collect(wg sync.WaitGroup) {
	wg.Add(1)
	for true {
		for _, result := range this.resultList {
			openFiles, err := files.GetOpenFilesWrite(result.PID)

			if err != nil {
				log.Printf("Error getting open files for PID %d: %v", result.PID, err)
				continue
			}

			networkConnection, err := network.GetNetworkConnection(result.PID)

			if err != nil {
				log.Printf("Error getting network connection for PID %d: %v", result.PID, err)
				continue
			}

			candidate := newCandidate(
				psinfo.NewProcessInfo(int32(result.PID)),
				networkConnection,
				openFiles,
			)

			log.Printf("Input event result: pid=%d", candidate)
		}
	}
}
