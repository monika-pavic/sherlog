package core

import (
	"fmt"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type Collector struct {
	candidateList *[]candidates.ICandidate
	candidateMu   *sync.Mutex
}

func (c *Collector) BigCollect() {
	logger.AppLogger.Info("[Collect] Start Routine")
	for {
		if c.candidateMu == nil || c.candidateList == nil {
			time.Sleep(5 * time.Second)
			continue
		}

		c.candidateMu.Lock()
		logger.AppLogger.Info(fmt.Sprintf("[Collect] Update information of %d candidates", len(*c.candidateList)))

		toCopy, removed := helpers.Filter(*c.candidateList, func(i candidates.ICandidate) bool { return helpers.ProcessExists(i.GetPID()) })
		if len(removed) > 0 {
			logger.AppLogger.Info(fmt.Sprintf("[Collect] Removed non-existing candidate(s) with pid(s) %v", helpers.Map(removed, func(c candidates.ICandidate) int { return c.GetPID() })))
		}
		*c.candidateList = toCopy

		for _, can := range *c.candidateList {
			if helpers.ProcessExists(can.GetPID()) {
				can.Collect()
			} else {
				logger.AppLogger.Info(fmt.Sprintf("[Collect] Skip collecting removed candidate for pid %d", can.GetPID()))
			}
		}

		c.candidateMu.Unlock()
		time.Sleep(5 * time.Second)
	}
}
