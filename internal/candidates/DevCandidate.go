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

type InputCandidate struct {
	mu          sync.RWMutex
	PID         int
	ProcessInfo psinfo.ProcessInfo
	NetworkInfo network.NetworkInformation
	OpenFile    files.FileInformation
}

func (dc *InputCandidate) Collect() {
	for true {
		dc.mu.Lock()
		fmt.Printf("%s is collecting development data", dc.PID)
		networkInfo, err := network.GetNetworkInformation(dc.PID)
		if err != nil {
			log.Println("Error collecting network information:", err)
		}
		dc.NetworkInfo = networkInfo
		openfile, err := files.GetOpenFileInformation(dc.PID)
		if err != nil {
			log.Println("Error collecting file information:", err)
		}
		dc.OpenFile = openfile
		dc.ProcessInfo = psinfo.NewProcessInfo(dc.PID)
		dc.mu.Unlock()
		time.Sleep(10 * time.Second)
	}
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
