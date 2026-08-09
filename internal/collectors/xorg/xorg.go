package xorg

import (
	"fmt"

	"github.com/BurntSushi/xgbutil"
	"github.com/BurntSushi/xgbutil/ewmh"
)

var ActiveWindows []int
var Conn *xgbutil.XUtil

// Get all list of PIDs of visible X11 windows using xgbutil and ewmh -> in checks
func GetActiveX11Windows() error {
	if Conn == nil {
		X, err := xgbutil.NewConn()

		if err != nil {
			return err
		}
		Conn = X
	}

	windows, err := ewmh.ClientListGet(Conn)
	if err != nil {
		Conn = nil
		return err
	}

	var pids []int
	for _, win := range windows {
		pid, err := ewmh.WmPidGet(Conn, win)
		if err == nil && pid > 0 {
			pids = append(pids, int(pid))
		} else if err != nil {
			fmt.Printf("Error occurred while fetching PID for window %v: %v\n", win, err)
		}
	}

	ActiveWindows = pids
	return nil
}
