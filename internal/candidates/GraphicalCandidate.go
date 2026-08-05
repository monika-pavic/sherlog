package candidates

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type GraphicalCandidate struct {
	mu            sync.Mutex
	PID           int
	ProcessInfo   psinfo.ProcessInfo
	NetworkInfo   network.NetworkInformation
	OpenFile      files.FileInformation
	X11SocketPath string
	Notified      bool
}

func (gc *GraphicalCandidate) Collect() {
	logger.AppLogger.Debug(fmt.Sprintf("[CANDIDATE(GRAPHICAL)] %d is collecting", gc.PID))
	networkInfo, err := network.GetNetworkInformation(gc.PID)
	if err != nil {
		logger.AppLogger.Error(fmt.Sprintf("[CANDIDATE(GRAPHICAL)] Error collecting network information (%d)", gc.PID), err)
	}
	gc.NetworkInfo = networkInfo
	openfile, err := files.GetOpenFileInformation(gc.PID)
	if err != nil {
		logger.AppLogger.Error(fmt.Sprintf("[CANDIDATE(GRAPHICAL)] Error collecting file information (%d)", gc.PID), err)
	}
	gc.OpenFile = openfile
	gc.ProcessInfo = psinfo.NewProcessInfo(gc.PID)
}

func (gc *GraphicalCandidate) GetPID() int {
	return gc.PID
}

func (gc *GraphicalCandidate) GetType() CandidateType {
	return Graphical
}

func (gc *GraphicalCandidate) GetIdentifier() string {
	return strconv.Itoa(gc.PID)
}

func (gc *GraphicalCandidate) IsActive() bool {
	if gc.PID <= 0 {
		return false
	}

	_, err := os.Stat(filepath.Join("/proc", strconv.Itoa(gc.PID)))
	return err == nil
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

func (kc *GraphicalCandidate) HasBeenNotified() bool {
	return kc.Notified
}

func (iec *GraphicalCandidate) ToString() string {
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

func (kc *GraphicalCandidate) SetKernelInformation(moduleName string, timestamp uint64, comm string) {
	// DO nothing, as this method is not applicable for GraphicalCandidate
}

func (kc *GraphicalCandidate) SetGraphicalInformation(socketPath string) {
	kc.X11SocketPath = socketPath
}

func (kc *GraphicalCandidate) SetNotified() {
	kc.Notified = true
}

func resolveDNS(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		if logger.AppLogger != nil {
			logger.AppLogger.Debug(fmt.Sprintf("resolveDNS skip %q: %v", addr, err))
		}
		return ""
	}

	host = strings.Trim(host, "[]")
	if logger.AppLogger != nil {
		logger.AppLogger.Debug(fmt.Sprintf("resolveDNS lookup %s", host))
	}

	names, err := net.LookupAddr(host)
	if err != nil {
		if logger.AppLogger != nil {
			logger.AppLogger.Debug(fmt.Sprintf("resolveDNS %s failed: %v", host, err))
		}
		return ""
	}
	if len(names) == 0 {
		if logger.AppLogger != nil {
			logger.AppLogger.Debug(fmt.Sprintf("resolveDNS %s returned no results", host))
		}
		return ""
	}
	if logger.AppLogger != nil {
		logger.AppLogger.Debug(fmt.Sprintf("resolveDNS %s -> %v", host, names))
	}
	return strings.TrimSuffix(names[0], ".")

}
