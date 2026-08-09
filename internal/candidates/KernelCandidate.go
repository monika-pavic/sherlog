package candidates

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/kernel"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type KernelCandidate struct {
	PID         int
	ModuleName  string
	Comm        string
	Timestamp   uint64
	ProcessInfo psinfo.ProcessInfo
	NetworkInfo network.NetworkInformation
	OpenFile    files.FileInformation
	ModuleInfo  kernel.ModuleInfo
	Notified    bool
}

func (kc *KernelCandidate) Collect() {
	if helpers.ProcessExists(kc.PID) {
		kc.ProcessInfo = psinfo.NewProcessInfo(kc.PID)

		kc.ProcessInfo.Cmd = kc.Comm
		networkInfo, err := network.GetNetworkInformation(kc.PID)
		if err != nil {
			logger.AppLogger.Error("", err)
		}
		kc.NetworkInfo = networkInfo

	} else {
		kc.ProcessInfo = psinfo.ProcessInfo{
			Pid:  kc.ProcessInfo.Pid,
			Ppid: -1,
			Cmd:  kc.Comm,
		}
	}
	moduleInfo, err := kernel.GetModuleInformation(kc.ModuleName)
	if err != nil {
		return
	}
	moduleInfo.Timestamp = kc.Timestamp
	moduleInfo.Command = kc.Comm
	kc.ModuleInfo = *moduleInfo
}

func (kc *KernelCandidate) GetPID() int {
	return kc.PID
}

func (kc *KernelCandidate) GetType() CandidateType {
	return Kernel
}

func (kc *KernelCandidate) GetIdentifier() string {
	return kc.ModuleName
}

func (kc *KernelCandidate) IsActive() bool {
	_, err := os.Stat(filepath.Join("/sys/module", kc.ModuleName))
	return err == nil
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

func (kc *KernelCandidate) GetModuleInformation() kernel.ModuleInfo {
	return kc.ModuleInfo
}

func (kc *KernelCandidate) HasBeenNotified() bool {
	return kc.Notified
}

func (kc *KernelCandidate) ToString() string {
	if kc == nil {
		return "<nil>"
	}

	var buf strings.Builder

	buf.WriteString("╔════════════════════════════════════════════════════════════════╗\n")
	buf.WriteString("║           KERNEL CANDIDATE                                     ║\n")
	buf.WriteString("╚════════════════════════════════════════════════════════════════╝\n\n")

	buf.WriteString(fmt.Sprintf("PID: %d\n", kc.PID))
	buf.WriteString("=== Module Information ===\n")
	buf.WriteString(kc.ModuleInfo.ToString())

	buf.WriteString(kc.ProcessInfo.ToString())
	buf.WriteString(kc.NetworkInfo.ToString())
	buf.WriteString(kc.OpenFile.ToString())

	return buf.String()
}

func (kc *KernelCandidate) SetKernelInformation(moduleName string, timestamp uint64, comm string) {
	kc.ModuleName = moduleName
	kc.Timestamp = timestamp
	kc.Comm = comm
}

func (kc *KernelCandidate) SetGraphicalInformation(socketPath string) {
	// KernelCandidate does not have graphical information, so this method does nothing.
}

func (kc *KernelCandidate) SetNotified() {
	kc.Notified = true
}
