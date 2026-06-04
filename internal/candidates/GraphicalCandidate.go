package candidates

import (
	"fmt"
	"log"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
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
		fmt.Printf("%s is collecting graphical data", gc.PID)
		networkInfo, err := network.GetNetworkInformation(gc.PID)
		if err != nil {
			log.Println("Error collecting network information:", err)
		}
		gc.NetworkInfo = networkInfo
		openfile, err := files.GetOpenFileInformation(gc.PID)
		if err != nil {
			log.Println("Error collecting file information:", err)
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
