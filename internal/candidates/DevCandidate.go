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


// TODO:
// - Improve error handling return error and central logger instead of fmt.Printf and log.Println
// - Call collectors as go routines with individual timers
func (ic *InputCandidate) Collect() {
	for {
		ic.mu.Lock()
		fmt.Printf("%d is collecting development data", ic.PID)
		networkInfo, err := network.GetNetworkInformation(ic.PID)
		if err != nil {
			log.Println("Error collecting network information:", err)
		}
		ic.NetworkInfo = networkInfo
		openfile, err := files.GetOpenFileInformation(ic.PID)
		if err != nil {
			log.Println("Error collecting file information:", err)
		}
		ic.OpenFile = openfile
		ic.ProcessInfo = psinfo.NewProcessInfo(ic.PID)
		ic.mu.Unlock()
		time.Sleep(10 * time.Second)
	}
}

func (ic *InputCandidate) GetPID() int {
	return ic.PID
}

func (ic *InputCandidate) GetType() CandidateType {
	return Input
}

func (ic *InputCandidate) GetProcessInformation() psinfo.ProcessInfo {
	return ic.ProcessInfo
}

func (ic *InputCandidate) GetNetworkInformation() network.NetworkInformation {
	return ic.NetworkInfo
}

func (ic *InputCandidate) GetOpenFileInformation() files.FileInformation {
	return ic.OpenFile
}
