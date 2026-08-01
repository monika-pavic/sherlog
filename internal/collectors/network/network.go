package network

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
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
	PID        int
	LocalAddr  string
	RemoteAddr string
	RemoteDNS  string // resolve RemoteAdress (IP) into DNS
	Protocol   string
	State      string
	Inode      uint64
}

func (ni *NetworkInformation) ToString() string {
	var buf strings.Builder

	buf.WriteString("=== Network Information ===\n")

	// Network Connections
	buf.WriteString("\nNetwork Connections:\n")
	if len(ni.NetworkConnections) == 0 {
		buf.WriteString("  (none)\n")
	} else {
		buf.WriteString(fmt.Sprintf("  %-8s %-20s %-20s %-10s %-15s %-15s\n",
			"PID", "Local Address", "Remote Address", "Protocol", "State", "Inode"))
		buf.WriteString("  ")
		buf.WriteString(strings.Repeat("-", 98))
		buf.WriteString("\n")

		for _, conn := range ni.NetworkConnections {
			buf.WriteString(fmt.Sprintf("  %-8d %-20s %-20s %-10s %-15s %-15d\n",
				conn.PID, conn.LocalAddr, conn.RemoteAddr, conn.Protocol, conn.State, conn.Inode))
		}
	}

	// Socket References
	buf.WriteString("\nSocket References:\n")
	if len(ni.SocketRefs) == 0 {
		buf.WriteString("  (none)\n")
	} else {
		buf.WriteString(fmt.Sprintf("  %-8s %-15s\n", "PID", "Inode"))
		buf.WriteString("  ")
		buf.WriteString(strings.Repeat("-", 25))
		buf.WriteString("\n")

		for _, ref := range ni.SocketRefs {
			buf.WriteString(fmt.Sprintf("  %-8d %-15d\n", ref.PID, ref.Inode))
		}
	}

	buf.WriteString("\n")
	return buf.String()
}

func GetNetworkInformation(pid int) (NetworkInformation, error) {
	connections, err := getNetworkConnections(pid)

	if err != nil {
		return NetworkInformation{}, err
	}

	references, err := getSocketRefs(pid)

	if err != nil {
		return NetworkInformation{}, err
	}

	return NetworkInformation{
		NetworkConnections: connections,
		SocketRefs:         references,
	}, nil
}

func getSocketRefs(pid int) ([]SocketRef, error) {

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

// check for matches in /proc/net/tcp OR /tcp6 OR /udp OR /udp6

func resolveConnection(tablePath string, protocol string, inode uint64) (*NetworkConnection, error) {

	file, err := os.Open(tablePath)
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

		var localAddr string
		var remoteAddr string

		if protocol == "tcp6" {

			localAddr = decodeIPv6(localHex)
			remoteAddr = decodeIPv6(remoteHex)

		} else {
			localAddr = decodeIPv4(localHex)
			remoteAddr = decodeIPv4(remoteHex)
		}

		state := decodeTCPState(stateHex)

		conn := NetworkConnection{
			LocalAddr:  localAddr,
			RemoteAddr: remoteAddr,
			RemoteDNS:  resolveDNS(remoteAddr),
			Protocol:   protocol,
			State:      state,
			Inode:      inode,
		}

		return &conn, nil
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	//if nothing found:
	return nil, fmt.Errorf("connection not found")
}

func getNetworkConnections(pid int) ([]NetworkConnection, error) {

	var result []NetworkConnection

	socketRefs, err := getSocketRefs(pid)
	if err != nil {
		return nil, err
	}

	//try tcp
	for _, ref := range socketRefs {
		conn, err := resolveConnection("/proc/net/tcp", "tcp", ref.Inode)

		if err == nil {
			conn.PID = ref.PID
			result = append(result, *conn)

			continue
		}

		// try tcp6
		conn, err = resolveConnection("/proc/net/tcp6", "tcp6", ref.Inode)

		if err == nil {
			conn.PID = ref.PID
			result = append(result, *conn)
		}

		// try upd
		conn, err = resolveConnection("/proc/net/upd", "upd", ref.Inode)

		if err == nil {
			conn.PID = ref.PID
			result = append(result, *conn)
		}

		// try udp6
		conn, err = resolveConnection("/proc/net/upd6", "upd6", ref.Inode)

		if err == nil {
			conn.PID = ref.PID
			result = append(result, *conn)
		}
	}
	return result, nil
}

func decodeIPv4(addr string) string {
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

func decodeIPv6(addr string) string {
	parts := strings.Split(addr, ":")
	if len(parts) != 2 {
		return ""
	}
	ipHex := parts[0]
	portHex := parts[1]

	port, err := strconv.ParseUint(portHex, 16, 16)
	if err != nil {
		return ""
	}

	b, err := hex.DecodeString(ipHex)
	if err != nil || len(b) != 16 {
		return ""
	}

	ip := net.IP(b)

	return fmt.Sprintf("[%s]:%d", ip.String(), port)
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
