package candidates

import (
	"fmt"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
)

type KernelCandidate struct {
	PID         int
	ModuleName	string
	Timestamp	uint64
	ProcessInfo psinfo.ProcessInfo
	NetworkInfo network.NetworkInformation
	OpenFile    files.FileInformation

}

func (kc *KernelCandidate) Collect() {
	fmt.Printf("%s is collecting kernel data", kc.PID)
}

func (kc *KernelCandidate) GetPID() int {
	return kc.PID
}

func (kc *KernelCandidate) GetType() CandidateType {
	return Kernel
}

func (kc *KernelCandidate) GetProcessInformation() psinfo.ProcessInfo {
	return kc.ProcessInfo
}

func (kc *KernelCandidate) GetNetworkInformation() network.NetworkInformation {
	return kc.NetworkInfo
}

func (kc *KernelCandidate) GetOpenFileInformation() files.FileInformation {
	return kc.OpenFile
}
