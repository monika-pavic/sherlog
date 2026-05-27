package network

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type NetworkInformation struct {
	NetworkConnections []NetworkConnection
	SocketRefs         []SocketRef
}

type SocketRef struct {
	PID   int
	Inode uint64
}

type NetworkConnection struct {
	PID int

	LocalAddr  string
	RemoteAddr string
	Protocol   string
	State      string

	Inode uint64
}

func GetSocketRefs(pid int) ([]SocketRef, error) {

	var result []SocketRef

	seen := make(map[string]bool)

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

		//check for duplicates
		if seen[target] {
			continue
		}

		// extract inode
		s := strings.TrimPrefix(target, "socket:[")
		s = strings.TrimSuffix(s, "]")

		inode, err := strconv.ParseUint(s, 10, 64) // Turn string into uint
		if err != nil {
			continue
		}

		result = append(result, SocketRef{
			PID:   pid,
			Inode: inode,
		})

		seen[target] = true
	}

	return result, nil
}

// check for matches in /proc/net/tcp

func ResolveTCPConnection(inode uint64) (*NetworkConnection, error) {

	file, err := os.Open("/proc/net/tcp")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	//skip first line
	scanner.Scan()

	//loop through every tcp connection
	for scanner.Scan() {

		line := scanner.Text()

		//split columns
		fields := strings.Fields(line)

		if len(fields) < 10 {
			continue
		}

		inodeField := fields[9] //inode field that needs to be matched with the extracted inode

		tcpInode, err := strconv.ParseUint(inodeField, 10, 64)
		if err != nil {
			continue
		}

		// check if inode matches socket inode
		if tcpInode != inode {
			continue
		}

		// extract connection data
		localHex := fields[1]
		remoteHex := fields[2]
		stateHex := fields[3]

		localAddr := decodeHexAddress(localHex)
		remoteAddr := decodeHexAddress(remoteHex)
		state := decodeTCPState(stateHex)

		conn := NetworkConnection{
			LocalAddr:  localAddr,
			RemoteAddr: remoteAddr,
			Protocol:   "tcp",
			State:      state,
			Inode:      inode,
		}

		return &conn, nil
	}

	//if nothing found:
	return nil, fmt.Errorf("connection not found")
}

func GetNetworkConnection(pid int) ([]NetworkConnection, error) {

	var result []NetworkConnection

	socketRefs, err := GetSocketRefs(pid)
	if err != nil {
		return nil, err
	}

	for _, ref := range socketRefs {

		conn, err := ResolveTCPConnection(ref.Inode)
		if err != nil {
			continue
		}

		conn.PID = ref.PID

		result = append(result, *conn)
	}

	return result, nil
}

func decodeHexAddress(addr string) string {
	parts := strings.Split(addr, ":")
	if len(parts) != 2 {
		return ""
	}

	ipHex := parts[0]
	portHex := parts[1]

	// port
	port, err := strconv.ParseUint(portHex, 16, 16)
	if err != nil {
		return ""
	}

	// IP (IPv4 little endian)
	b, err := hex.DecodeString(ipHex)
	if err != nil || len(b) != 4 {
		return ""
	}

	// reverse byte order
	ip := fmt.Sprintf("%d.%d.%d.%d", b[3], b[2], b[1], b[0])

	return fmt.Sprintf("%s:%d", ip, port)
}

func decodeTCPState(state string) string {
	states := map[string]string{
		"01": "ESTABLISHED",
		"02": "SYN_SENT",
		"03": "SYN_RECV",
		"04": "FIN_WAIT1",
		"05": "FIN_WAIT2",
		"06": "TIME_WAIT",
		"07": "CLOSE",
		"08": "CLOSE_WAIT",
		"09": "LAST_ACK",
		"0A": "LISTEN",
		"0B": "CLOSING",
	}

	if s, ok := states[strings.ToUpper(state)]; ok {
		return s
	}

	return "UNKNOWN"
}
