package candidates

import (
	"fmt"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
)

type InputCandidate struct {
	PID         int
	ProcessInfo psinfo.ProcessInfo
	NetworkInfo network.NetworkInformation
	OpenFile    files.FileInformation
}

func (dc *InputCandidate) Collect() {
	fmt.Printf("%s is collecting development data", dc.PID)
}

func (dc *InputCandidate) GetPID() int {
	return dc.PID
}

func (dc *InputCandidate) GetType() CandidateType {
	return Input
}

func (kc *InputCandidate) GetProcessInformation() psinfo.ProcessInfo {
	return kc.ProcessInfo
}

func (kc *InputCandidate) GetNetworkInformation() network.NetworkInformation {
	return kc.NetworkInfo
}

func (kc *InputCandidate) GetOpenFileInformation() files.FileInformation {
	return kc.OpenFile
}
