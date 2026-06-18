package candidates

import (
	"fmt"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type InputEventCandidate struct {
	mu          sync.RWMutex
	PID         int
	ProcessInfo psinfo.ProcessInfo
	NetworkInfo network.NetworkInformation
	OpenFile    files.FileInformation
}

func (dc *InputEventCandidate) Collect() {
	logger.AppLogger.Debug(fmt.Sprintf("[CANDIDATE(INPUTEVENT)] %d is collecting", dc.PID))
	networkInfo, err := network.GetNetworkInformation(dc.PID)
	if err != nil {
		logger.AppLogger.Error(fmt.Sprintf("[CANDIDATE(INPUTEVENT)] Error collecting network information (%d): %s", dc.PID, err.Error()))
	}
	dc.NetworkInfo = networkInfo
	openfile, err := files.GetOpenFileInformation(dc.PID)
	if err != nil {
		logger.AppLogger.Error(fmt.Sprintf("[CANDIDATE(INPUTEVENT)] Error collecting file information (%d): %s", dc.PID, err.Error()))
	}
	dc.OpenFile = openfile
	dc.ProcessInfo = psinfo.NewProcessInfo(dc.PID)
}

func (dc *InputEventCandidate) GetPID() int {
	return dc.PID
}

func (dc *InputEventCandidate) GetType() CandidateType {
	return Input
}

func (kc *InputEventCandidate) GetProcessInformation() psinfo.ProcessInfo {
	return kc.ProcessInfo
}

func (kc *InputEventCandidate) GetNetworkInformation() network.NetworkInformation {
	return kc.NetworkInfo
}

func (kc *InputEventCandidate) GetOpenFileInformation() files.FileInformation {
	return kc.OpenFile
}
