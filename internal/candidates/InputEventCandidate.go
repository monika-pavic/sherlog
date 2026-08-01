package candidates

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type InputEventCandidate struct {
	mu          sync.Mutex
	PID         int
	EventFiles  []string
	OpenedAt    time.Time
	ClosedAt    *time.Time
	ProcessInfo psinfo.ProcessInfo
	NetworkInfo network.NetworkInformation
	OpenFile    files.FileInformation
	AccessCount int
	Notified    bool
}

func (dc *InputEventCandidate) Collect() {
	logger.AppLogger.Debug(fmt.Sprintf("[CANDIDATE(INPUTEVENT)] %d is collecting", dc.PID))
	networkInfo, err := network.GetNetworkInformation(dc.PID)
	if err != nil {
		logger.AppLogger.Error(fmt.Sprintf("[CANDIDATE(INPUTEVENT)] Error collecting network information (%d)", dc.PID), err)
	}
	dc.NetworkInfo = networkInfo
	openfile, err := files.GetOpenFileInformation(dc.PID)
	if err != nil {
		logger.AppLogger.Error(fmt.Sprintf("[CANDIDATE(INPUTEVENT)] Error collecting file information (%d)", dc.PID), err)
	}
	dc.OpenFile = openfile
	dc.ProcessInfo = psinfo.NewProcessInfo(dc.PID)
}

func (dc *InputEventCandidate) GetPID() int {
	return dc.PID
}

func (dc *InputEventCandidate) GetType() CandidateType {
	return Input
}

func (dc *InputEventCandidate) GetIdentifier() string {
	return strconv.Itoa(dc.PID)
}

func (dc *InputEventCandidate) IsActive() bool {
	if dc.PID <= 0 {
		return false
	}

	_, err := os.Stat(filepath.Join("/proc", strconv.Itoa(dc.PID)))
	return err == nil
}

func (kc *InputEventCandidate) GetProcessInformation() psinfo.ProcessInfo {
	return kc.ProcessInfo
}

func (kc *InputEventCandidate) GetNetworkInformation() network.NetworkInformation {
	return kc.NetworkInfo
}

func (kc *InputEventCandidate) GetOpenFileInformation() files.FileInformation {
	return kc.OpenFile
}

func (kc *InputEventCandidate) HasBeenNotified() bool {
	return kc.Notified
}

func (iec *InputEventCandidate) ToString() string {
	if iec == nil {
		return "<nil>"
	}

	var buf strings.Builder

	buf.WriteString("╔════════════════════════════════════════════════════════════════╗\n")
	buf.WriteString("║           INPUT EVENT CANDIDATE                                ║\n")
	buf.WriteString("╚════════════════════════════════════════════════════════════════╝\n\n")

	// Process Information
	buf.WriteString(iec.ProcessInfo.ToString())

	// Network Information
	buf.WriteString(iec.NetworkInfo.ToString())

	// File Information
	buf.WriteString(iec.OpenFile.ToString())

	return buf.String()
}

func (kc *InputEventCandidate) SetKernelInformation(moduleName string, timestamp uint64, comm string) {
	// DO nothing, as this method is not applicable for InputEventCandidate
}

func (kc *InputEventCandidate) SetGraphicalInformation(socketPath string) {
	// DO nothing, as this method is not applicable for InputEventCandidate
}

func (kc *InputEventCandidate) SetNotified() {
	kc.Notified = true
}
