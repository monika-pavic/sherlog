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
)

type KernelCandidate struct {
	PID         int
	ModuleName  string
	Timestamp   uint64
	ProcessInfo psinfo.ProcessInfo
	NetworkInfo network.NetworkInformation
	OpenFile    files.FileInformation
	ModuleInfo  kernel.ModuleInfo
	Notified    bool
}

func (kc *KernelCandidate) Collect() {
	kc.ProcessInfo = psinfo.NewProcessInfo(kc.PID)
	moduleInfo, err := kernel.GetModuleInformation(kc.ModuleName)
	if err != nil {
		return
	}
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
	buf.WriteString(fmt.Sprintf("Module Name: %s\n", kc.ModuleName))
	buf.WriteString(fmt.Sprintf("Timestamp: %d\n", kc.Timestamp))
	buf.WriteString(fmt.Sprintf("Notified: %t\n\n", kc.Notified))

	buf.WriteString(kc.ProcessInfo.ToString())
	buf.WriteString(kc.NetworkInfo.ToString())
	buf.WriteString(kc.OpenFile.ToString())
	buf.WriteString("=== Module Information ===\n")
	buf.WriteString(kc.ModuleInfo.ToString())

	return buf.String()
}

func (kc *KernelCandidate) SetKernelInformation(moduleName string, timestamp uint64, comm string) {
	kc.ModuleName = moduleName
	kc.Timestamp = timestamp
	kc.ProcessInfo.Cmd = comm
}

func (kc *KernelCandidate) SetGraphicalInformation(socketPath string) {
	// KernelCandidate does not have graphical information, so this method does nothing.
}

func (kc *KernelCandidate) SetNotified() {
	kc.Notified = true
}
