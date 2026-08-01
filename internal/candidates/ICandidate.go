package candidates

import (
	"fmt"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
)

type ICandidate interface {
	Collect()
	GetPID() int
	GetType() CandidateType
	IsActive() bool
	GetIdentifier() string
	GetProcessInformation() psinfo.ProcessInfo
	GetNetworkInformation() network.NetworkInformation
	GetOpenFileInformation() files.FileInformation
	HasBeenNotified() bool
	ToString() string
	SetKernelInformation(moduleName string, timestamp uint64, comm string)
	SetGraphicalInformation(socketPath string)
	SetNotified()
}

type CandidateType string

const (
	Kernel    CandidateType = "kernel"
	Input     CandidateType = "input"
	Graphical CandidateType = "graphical"
)

type CandidateFactory struct{}

func CreateCandidate(candidateType CandidateType, Pid int) (ICandidate, error) {
	switch candidateType {
	case Input:
		return &InputEventCandidate{PID: Pid}, nil
	case Graphical:
		return &GraphicalCandidate{PID: Pid}, nil
	case Kernel:
		return &KernelCandidate{PID: Pid}, nil
	default:
		return nil, fmt.Errorf("unknown candidate type: %s", candidateType)
	}
}
