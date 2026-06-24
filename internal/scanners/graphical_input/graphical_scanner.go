package graphicalinput

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/watson"
	
	"github.com/BurntSushi/xgbutil"
	"github.com/BurntSushi/xgbutil/ewmh"
)

type GraphicalScanner struct {
	windowPids  []int
	x11Pids     *[]int
	ebpfRunning bool
	ebpfMu      sync.Mutex
}

func NewGraphicalScanner() *GraphicalScanner {
	return &GraphicalScanner{windowPids: make([]int, 0), x11Pids: &[]int{}, ebpfRunning: false}
}

func (s *GraphicalScanner) GetType() candidates.CandidateType {
	return candidates.Graphical
}

// Scan findet alle verdächtigen X11 Prozesse
func (s *GraphicalScanner) Scan() ([]candidates.ICandidate, error) {
	logger.AppLogger.Debug("Check ebpf already started")
	s.ebpfMu.Lock()
	if !s.ebpfRunning {
		logger.AppLogger.Debug("Starting ebpf routine")
		go s.startEbpf()
		s.ebpfRunning = true
	}
	s.ebpfMu.Unlock()
	logger.AppLogger.Debug("Check ended")

	currWindowPids, err := getActiveX11Windows()
	if err != nil {
		return nil, err
	}
	s.windowPids = currWindowPids

	s.ebpfMu.Lock()
	logger.AppLogger.Debug(fmt.Sprintf("Pids of active Windows: %v", s.windowPids))
	logger.AppLogger.Debug(fmt.Sprintf("Pids of registered x11: %v", s.x11Pids))

	var results []candidates.ICandidate
	for _, pid := range *s.x11Pids {
		if watson.Contains(s.windowPids, func(windowpid int) bool { return windowpid == pid }) {
			continue
		}
		new, err := candidates.CreateCandidate(candidates.Graphical, pid)
		if err != nil {
			continue
		}
		results = append(results, new)
	}
	s.ebpfMu.Unlock()
	return results, nil
}

func (s *GraphicalScanner) ebpfRoutineStopped() {
	s.ebpfMu.Lock()
	s.ebpfRunning = false
	s.ebpfMu.Unlock()
	logger.AppLogger.Error("[SCAN] Error during EBPF graphical scan ", nil)

}

func (s *GraphicalScanner) startEbpf() {
	defer s.ebpfRoutineStopped()

	bpftraceScript := `
struct sockaddr_un {
	unsigned short sun_family;
	char sun_path[108];
};
tracepoint:syscalls:sys_enter_connect {
	$addr = (struct sockaddr_un *)args->uservaddr;
	if (strcontains($addr->sun_path, "X11")) {
		printf( "X11 CONNECT pid=%d comm=%s socket=%s\n", pid, comm, $addr->sun_path );
	}
}
`
	cmd := exec.Command("sudo", "bpftrace", "-e", strings.TrimSpace(bpftraceScript))

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}

	cmd.Stderr = os.Stderr

	scanner := bufio.NewScanner(stdout)
	rePid := regexp.MustCompile(`pid=(\d+)`)
	reComm := regexp.MustCompile(`comm=([^ ]+)`)

	if err := cmd.Start(); err != nil {
		return
	}

	for scanner.Scan() {
		line := scanner.Text()
		pidMatches := rePid.FindStringSubmatch(line)
		commMatches := reComm.FindStringSubmatch(line)

		logger.AppLogger.Debug(line)
		if len(commMatches) > 1 {

			if commMatches[1] == "xprop" || commMatches[1] == "xwininfo" {
				continue
			}
		}
		if len(pidMatches) > 1 {
			pidAsInt, _ := strconv.Atoi(pidMatches[1])
			s.ebpfMu.Lock()
			if !watson.Contains(*s.x11Pids, func(oldPid int) bool {
				return oldPid == pidAsInt
			}) {
				*s.x11Pids = append(*s.x11Pids, pidAsInt)
			}
			s.ebpfMu.Unlock()
			logger.AppLogger.Debug("Graphical EBPF scan found " + pidMatches[1])
		}
	}

}


func getActiveX11Windows() ([]int, error) {
	X, err := xgbutil.NewConn()
	if err != nil {
		return nil, err
	}

	windows, err := ewmh.ClientListGet(X)
	if err != nil {
		return nil, err
	}

	var pids []int
	for _, win := range windows {
		pid, err := ewmh.WmPidGet(X, win)
		if err == nil && pid > 0 {
			pids = append(pids, int(pid))
		}
	}
	return pids, nil
}
