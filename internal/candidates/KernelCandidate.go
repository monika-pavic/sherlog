package candidates

import (
	"fmt"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
)

type KernelCandidate struct {
	PID             int
	ModuleName      string
	Timestamp       uint64
	ProcessInfo     psinfo.ProcessInfo
	NetworkInfo     network.NetworkInformation
	OpenFile        files.FileInformation
	Notified bool
}

func (kc *KernelCandidate) Collect() {
	kc.ProcessInfo = psinfo.NewProcessInfo(kc.PID)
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

func (kc *KernelCandidate) HasBeenNotified() bool{
	return kc.Notified
}

func (iec *KernelCandidate) ToString() string {
	if iec == nil {
		return "<nil>"
	}

	var buf strings.Builder

	buf.WriteString("╔════════════════════════════════════════════════════════════════╗\n")
	buf.WriteString("║           INPUT EVENT CANDIDATE                                ║\n")
	buf.WriteString("╚════════════════════════════════════════════════════════════════╝\n\n")

	// Process Information
	buf.WriteString(fmt.Sprintf("PID: %d", iec.PID))

	// Network Information
	buf.WriteString(fmt.Sprintf("Module Name: %s", iec.ModuleName))

	// File Information
	buf.WriteString(fmt.Sprintf("Timestamp: %d", iec.Timestamp))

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
