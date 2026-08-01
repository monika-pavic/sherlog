package graphicalinput

import (
	"fmt"
	"os"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/ebpf"

	"github.com/BurntSushi/xgbutil"
	"github.com/BurntSushi/xgbutil/ewmh"
)

type GraphicalScanner struct {
	visibleX11Windows map[int]bool
	x11Pids           map[int]bool
	x11Listener           *ebpf.X11SocketListener
}

func NewGraphicalScanner() *GraphicalScanner {
	listener, err := ebpf.NewX11SocketListener()
	if err != nil {
		return &GraphicalScanner{visibleX11Windows: make(map[int]bool), x11Pids: make(map[int]bool)}
	}
	go listener.ReadRingBufferItems() // Start reading events from the eBPF ring buffer in a separate goroutine
	return &GraphicalScanner{visibleX11Windows: make(map[int]bool), x11Pids: make(map[int]bool), x11Listener: listener}
}

func (s *GraphicalScanner) GetType() candidates.CandidateType {
	return candidates.Graphical
}

func (s *GraphicalScanner) Scan() ([]candidates.ICandidate, error) {
	if s.x11Listener == nil {
		return nil, fmt.Errorf("x11 socket listener is not initialized")
	}

	// Update the list of currently visible X11 windows
	currWindowPids, err := getActiveX11Windows()
	if err != nil {
		return nil, err
	}
	s.visibleX11Windows = make(map[int]bool)
	for _, pid := range currWindowPids {
		s.visibleX11Windows[pid] = true
	}

	var results []candidates.ICandidate

	// Read the eBPF Ringbuffer events from the channel
	for {
		select {
		case client, ok := <-s.x11Listener.Events:
			if !ok {
				return nil, fmt.Errorf("x11 event channel closed")
			}

			if !isValidX11Socket(client.Socket) {
				continue
			}

			if s.visibleX11Windows[int(client.PID)] {
				continue
			}

			if pidIsSherlog(int(client.PID)) {
				continue
			}
			
			newCandidate, err := candidates.CreateCandidate(candidates.Graphical, int(client.PID))
			if err != nil {
				continue
			}
			newCandidate.SetGraphicalInformation(client.Socket)

			results = append(results, newCandidate)

		default:
			return results, nil
		}
	}
}

func isValidX11Socket(socketPath string) bool {
	// TODO: Implement if config is set to check for valid X11 socket paths
	return true
}

func pidIsSherlog(pid int) bool {
	return (pid == os.Getpid())
}

// Get all list of PIDs of visible X11 windows using xgbutil and ewmh -> in checks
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
		} else if err != nil {
			fmt.Printf("Error occurred while fetching PID for window %v: %v\n", win, err)
		}
	}

	return pids, nil
}
