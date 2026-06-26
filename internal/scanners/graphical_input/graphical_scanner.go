package graphicalinput

import (
	"fmt"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/ebpf"

	"github.com/BurntSushi/xgbutil"
	"github.com/BurntSushi/xgbutil/ewmh"
)

type GraphicalScanner struct {
	visibleX11Windows map[int]bool
	x11Pids           map[int]bool
	x11Hook     *ebpf.X11SocketListener
}

func NewGraphicalScanner() *GraphicalScanner {
	hook, err := ebpf.HookX11SocketListener()
	if err != nil {
		return &GraphicalScanner{visibleX11Windows: make(map[int]bool), x11Pids: make(map[int]bool), x11Hook: hook}
	}
	return &GraphicalScanner{visibleX11Windows: make(map[int]bool), x11Pids: make(map[int]bool), x11Hook: nil}
}

func (s *GraphicalScanner) GetType() candidates.CandidateType {
	return candidates.Graphical
}


func (s *GraphicalScanner) Scan() ([]candidates.ICandidate, error) {

	// Update the list of currently visible X11 windows
	currWindowPids, err := getActiveX11Windows()
	if err != nil {
		return nil, err
	}
	s.visibleX11Windows = make(map[int]bool)
	for _, pid := range currWindowPids {
		s.visibleX11Windows[pid] = true
	}

	// Get the list of PIDs of processes that have active X11 socket connections
	pids, err := s.x11Hook.ReadAvailable(0)
	if err != nil {
		return nil, err
	}

	for _, client := range pids {
		if !isValidX11Socket(client.Socket) {
			continue
		}
		// Add the PID to the list of PIDs with active X11 socket connections
		s.x11Pids[int(client.PID)] = true
	}

	var results []candidates.ICandidate

	for pid := range s.x11Pids {
		// Skip if the PID is in the list of visible X11 windows
		// This ensures that we only create candidates for processes that are not currently visible in the X11 environment
		if s.visibleX11Windows[pid] {
			continue
		}

		newCandidate, err := candidates.CreateCandidate(candidates.Graphical, pid)
		if err != nil {
			continue
		}
		results = append(results, newCandidate)
	}

	return results, nil
}


func isValidX11Socket(socketPath string) bool {
	// TODO: Implement if config is set to check for valid X11 socket paths
	return true
}


// Get all list of PIDs of visible X11 windows using xgbutil and ewmh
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
