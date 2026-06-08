package core

import (
	"fmt"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type Collector struct {
	candidateList *[]candidates.ICandidate
	candidateMu   *sync.RWMutex
}

func (c *Collector) BigCollect() {
	logger.AppLogger.Info("[Collect] Start Routine")
	for {
		c.candidateMu.Lock()
		logger.AppLogger.Info(fmt.Sprintf("[Collect] Update information of %d candidates", len(*c.candidateList)))
		for _, can := range *c.candidateList {
			can.Collect()
		}
		c.candidateMu.Unlock()
		time.Sleep(5 * time.Second)
	}
}
