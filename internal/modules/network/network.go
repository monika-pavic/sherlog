package network

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type NetworkConnection struct {
	// LocalAddr string
	// RemoteAddr string
	// Protocol string
	// State string
	Inode uint64
}

func GetNetworkConnections(pid int) ([]NetworkConnection, error) {
	var result []NetworkConnection

	fdDir := fmt.Sprintf("/proc/%d/fd", pid)

	fds, err := os.ReadDir(fdDir)
	if err != nil {
		return nil, err
	}
	// inner loop that goes through every fd (file)
	for _, file := range fds {
		fdPath := filepath.Join(fdDir, file.Name())

		target, err := os.Readlink(fdPath)
		if err != nil {
			continue
		}

		if !strings.HasPrefix(target, "socket:[") {
			continue
		}

		// extract inode
		s := strings.TrimPrefix(target, "socket:[")
		s = strings.TrimSuffix(s, "]")

		inode, err := strconv.ParseUint(s, 10, 64) // Turn string into uint
		if err != nil {
			continue
		}

		result = append(result, NetworkConnection{
			Inode: inode,
		})
	}

	return result, nil
}

// pid ist schon bekannt, wird bei aufruf der funktion mitgegeben I guess?? Fragen
