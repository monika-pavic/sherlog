package candidates

import (
	"fmt"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type GraphicalCandidate struct {
	mu          sync.RWMutex
	PID         int
	ProcessInfo psinfo.ProcessInfo
	NetworkInfo network.NetworkInformation
	OpenFile    files.FileInformation
}

func (gc *GraphicalCandidate) Collect() {
	for true {
		gc.mu.Lock()
		logger.AppLogger.Debug(fmt.Sprintf("[CANDIDATE(GRAPHICAL)] %d is collecting"))
		networkInfo, err := network.GetNetworkInformation(gc.PID)
		if err != nil {
			logger.AppLogger.Error(fmt.Sprintf("[CANDIDATE(GRAPHICAL)] Error collecting network information (%d): %s", gc.PID, err.Error()))
		}
		gc.NetworkInfo = networkInfo
		openfile, err := files.GetOpenFileInformation(gc.PID)
		if err != nil {
			logger.AppLogger.Error(fmt.Sprintf("[CANDIDATE(GRAPHICAL)] Error collecting file information (%d): %s", gc.PID, err.Error()))
		}
		gc.OpenFile = openfile
		gc.ProcessInfo = psinfo.NewProcessInfo(gc.PID)
		gc.mu.Unlock()
		time.Sleep(10 * time.Second)
	}
}

func (gc *GraphicalCandidate) GetPID() int {
	return gc.PID
}

func (gc *GraphicalCandidate) GetType() CandidateType {
	return Graphical
}

func (kc *GraphicalCandidate) GetProcessInformation() psinfo.ProcessInfo {
	return kc.ProcessInfo
}

func (kc *GraphicalCandidate) GetNetworkInformation() network.NetworkInformation {
	return kc.NetworkInfo
}

func (kc *GraphicalCandidate) GetOpenFileInformation() files.FileInformation {
	return kc.OpenFile
}
