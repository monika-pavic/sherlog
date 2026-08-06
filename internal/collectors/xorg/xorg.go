package xorg

import (
	"fmt"

	"github.com/BurntSushi/xgbutil"
	"github.com/BurntSushi/xgbutil/ewmh"
)

// Get all list of PIDs of visible X11 windows using xgbutil and ewmh -> in checks
func GetActiveX11Windows() ([]int, error) {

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
