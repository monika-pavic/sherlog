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

	currWindowPids, err := getAllWindowsPIDs()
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

func getAllWindowsPIDs() ([]int, error) {
	// Get all window IDs using xwininfo
	cmd := exec.Command("xwininfo", "-root", "-tree")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	// Extract all window IDs (hex format: 0x...)
	re := regexp.MustCompile(`0x[0-9a-f]+`)
	windowIDs := re.FindAllString(string(output), -1)

	results := make([]int, 0)
	// Process each window ID
	for _, win := range windowIDs {
		// Get window name using xprop WM_NAME
		nameCmd := exec.Command("xprop", "-id", win, "WM_NAME")
		nameOutput, err := nameCmd.Output()
		if err != nil {
			continue // Skip windows where xprop fails
		}
		name := strings.TrimSpace(string(nameOutput))
		name = strings.TrimPrefix(name, "WM_NAME(STRING) = ")
		name = strings.Trim(name, `"`)

		// Get PID using xprop _NET_WM_PID
		pidCmd := exec.Command("xprop", "-id", win, "_NET_WM_PID")
		pidOutput, err := pidCmd.Output()
		if err != nil {
			continue // Skip if PID retrieval fails
		}

		// Extract just the number from the PID output
		pidRe := regexp.MustCompile(`[0-9]+`)
		pidMatch := pidRe.FindString(string(pidOutput))

		// Only print if we have a PID
		if pidMatch != "" {
			pidAsInt, err := strconv.Atoi(pidMatch)
			if err != nil {
				return nil, fmt.Errorf("failed to convert pid %s to string: %w", pidMatch, err)
			}
			results = append(results, pidAsInt)
		}
	}
	return results, nil
}

// func getAllX11PIDs() ([]int, error) {
// 	bpftraceScript := `
// struct sockaddr_un {
// 	unsigned short sun_family;
// 	char sun_path[108];
// };
// tracepoint:syscalls:sys_enter_connect {
// 	$addr = (struct sockaddr_un *)args->uservaddr;
// 	if (strcontains($addr->sun_path, "X11")) {
// 		printf( "X11 CONNECT pid=%d comm=%s socket=%s\n", pid, comm, $addr->sun_path );
// 	}
// }
// `
// 	fmt.Println("execute ebpf")
// 	// Run bpftrace with sudo
// 	cmd := exec.Command("sudo", "bpftrace", "-e", strings.TrimSpace(bpftraceScript))
// 	fmt.Println("ebpf finished")
// 	// Get the output pipe
// 	stdout, err := cmd.StdoutPipe()
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
// 	}
// 	fmt.Println(stdout)
// 	cmd.Stderr = os.Stderr

// 	fmt.Println("create new Scanner")
// 	scanner := bufio.NewScanner(stdout)
// 	re := regexp.MustCompile(`pid=(\d+)`)
// 	fmt.Println("Start Scanner")

// 	fmt.Println("Start ebpf")
// 	// Start the command=
// 	if err := cmd.Start(); err != nil {
// 		return nil, fmt.Errorf("failed to start bpftrace: %w", err)
// 	}
// 	fmt.Println("ebpf was executed")
// 	// Slice to store PIDs
// 	var pids []int

// 	fmt.Println("Parse Output")
// 	// Parse output line by line
// 	for scanner.Scan() {
// 		line := scanner.Text()
// 		fmt.Println(line)
// 		matches := re.FindStringSubmatch(line)
// 		fmt.Println(matches)
// 		if len(matches) > 1 {
// 			fmt.Println(matches[1])
// 			pidAsInt, _ := strconv.Atoi(matches[1])
// 			pids = append(pids, pidAsInt)
// 		}
// 	}

// 	if err := scanner.Err(); err != nil {
// 		return nil, fmt.Errorf("error reading output: %w", err)
// 	}

// 	// Wait for the command to finish
// 	if err := cmd.Wait(); err != nil {
// 		return nil, fmt.Errorf("bpftrace failed: %w", err)
// 	}

// 	return pids, nil
// }

// func getAllX11PIDs(pidChan chan<- int) error {
// 	bpftraceScript := `
// struct sockaddr_un {
// 	unsigned short sun_family;
// 	char sun_path[108];
// };
// tracepoint:syscalls:sys_enter_connect {
// 	$addr = (struct sockaddr_un *)args->uservaddr;
// 	if (strcontains($addr->sun_path, "X11")) {
// 		printf( "X11 CONNECT pid=%d comm=%s socket=%s\n", pid, comm, $addr->sun_path );
// 	}
// }
// `
// 	fmt.Println("execute ebpf")
// 	cmd := exec.Command("sudo", "bpftrace", "-e", strings.TrimSpace(bpftraceScript))
// 	fmt.Println("ebpf finished")

// 	stdout, err := cmd.StdoutPipe()
// 	if err != nil {
// 		return fmt.Errorf("failed to create stdout pipe: %w", err)
// 	}

// 	cmd.Stderr = os.Stderr

// 	fmt.Println("create new Scanner")
// 	scanner := bufio.NewScanner(stdout)
// 	re := regexp.MustCompile(`pid=(\d+)`)
// 	fmt.Println("Start Scanner")

// 	fmt.Println("Start ebpf")
// 	if err := cmd.Start(); err != nil {
// 		return fmt.Errorf("failed to start bpftrace: %w", err)
// 	}
// 	fmt.Println("ebpf was executed")

// 	fmt.Println("Parse Output")
// 	for scanner.Scan() {
// 		line := scanner.Text()
// 		fmt.Println(line)
// 		matches := re.FindStringSubmatch(line)
// 		fmt.Println(matches)
// 		if len(matches) > 1 {
// 			fmt.Println(matches[1])
// 			pidAsInt, _ := strconv.Atoi(matches[1])
// 			pidChan <- pidAsInt
// 		}
// 	}

// 	if err := scanner.Err(); err != nil {
// 		return fmt.Errorf("error reading output: %w", err)
// 	}

// 	if err := cmd.Wait(); err != nil {
// 		return fmt.Errorf("bpftrace failed: %w", err)
// 	}

// 	return nil
// }
