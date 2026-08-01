package core

import (
	"fmt"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

// Tracks the simple open/closed lifecycle of an input-event handle.
type inputEventLifetimeState struct {
	openedAt time.Time
	closedAt *time.Time
	active   bool
}

type Collector struct {
	candidateList       *[]candidates.ICandidate
	candidateMu         *sync.Mutex
	inputEventLifetimes map[int]*inputEventLifetimeState
}

// Initializes the lifetime state map lazily so the collector can keep track of input-event handles without extra setup.
func (c *Collector) ensureInputEventLifetimeState() {
	if c.inputEventLifetimes == nil {
		c.inputEventLifetimes = make(map[int]*inputEventLifetimeState)
	}
}

// Updates the lifecycle timestamps for an input-event candidate based on the latest observed files.
func (c *Collector) updateInputEventCandidateLifetime(can candidates.ICandidate) {
	if can == nil {
		return
	}

	inputCandidate, isInputCandidate := can.(*candidates.InputEventCandidate)
	if !isInputCandidate {
		return
	}

	c.ensureInputEventLifetimeState()
	now := time.Now()

	state, hasState := c.inputEventLifetimes[inputCandidate.PID]
	if !hasState {
		state = &inputEventLifetimeState{}
		c.inputEventLifetimes[inputCandidate.PID] = state
	}

	if len(inputCandidate.EventFiles) > 0 {
		if !state.active {
			state.openedAt = now
			state.closedAt = nil
			state.active = true
		}
		inputCandidate.AccessCount++
	} else if state.active {
		closedAt := now
		state.closedAt = &closedAt
		state.active = false
	}

	inputCandidate.OpenedAt = state.openedAt
	inputCandidate.ClosedAt = state.closedAt
}

// Periodically refreshes existing candidates and keeps their simple lifetime state up to date.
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
				c.updateInputEventCandidateLifetime(can)
			} else {
				logger.AppLogger.Info(fmt.Sprintf("[Collect] Skip collecting removed candidate for pid %d", can.GetPID()))
			}
		}

		c.candidateMu.Unlock()
		time.Sleep(5 * time.Second)
	}
}
