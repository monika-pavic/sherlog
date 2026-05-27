package candidates

import (
	"fmt"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
)

type GraphicalCandidate struct {
	PID         int
	ProcessInfo psinfo.ProcessInfo
	NetworkInfo network.NetworkInformation
	OpenFile    files.FileInformation
}

func (gc *GraphicalCandidate) Collect() {
	fmt.Printf("%s is collecting graphical data", gc.PID)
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
