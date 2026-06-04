package candidates

import (
	"fmt"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
)

type ICandidate interface {
	Collect()
	GetPID() int
	GetType() CandidateType
	GetProcessInformation() psinfo.ProcessInfo
	GetNetworkInformation() network.NetworkInformation
	GetOpenFileInformation() files.FileInformation
}

type CandidateType string

const (
	Kernel    CandidateType = "kernel"
	Input     CandidateType = "input"
	Graphical CandidateType = "graphical"
)

type CandidateFactory struct{}

func createCandidateWithType(candidateType CandidateType, Pid int) (ICandidate, error) {
	switch candidateType {
	case Input:
		return &InputCandidate{PID: Pid}, nil
	case Graphical:
		return &GraphicalCandidate{PID: Pid}, nil
	case Kernel:
		return &KernelCandidate{PID: Pid}, nil
	default:
		return nil, fmt.Errorf("unknown candidate type: %s", candidateType)
	}
}
func InitializeCandidate(candidateType CandidateType, Pid int) (ICandidate, error) {
	createdCandidate, err := createCandidateWithType(candidateType, Pid)
	if err != nil {
		return nil, err
	}
	go createdCandidate.Collect()
	return createdCandidate, nil
}
