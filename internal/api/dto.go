package api

type ProcessInfo struct {
	PID        int    `json:"pid"`
	PPID       int    `json:"ppid"`
	Name       string `json:"name"`
	State      string `json:"state"`
	Cmd        string `json:"cmd"`
	Cmdline    string `json:"cmdline"`
	CreateTime int64  `json:"create_time"`
	BinPath    string `json:"bin_path"`

	UIDs     []uint32       `json:"uids"`
	Children []ChildProcess `json:"children"`

	CandidateTypes []string `json:"candidate_types"`
	EventFiles     []string `json:"event_files"`
	RiskScore      int      `json:"risk_score"`

	NetworkConnections []NetworkConnection `json:"network_connections"`
	SocketRefs         []SocketRef         `json:"socket_refs"`
	OpenFiles          []OpenFile          `json:"open_files"`
	GraphicalSignals   []GraphicalSignal   `json:"graphical_signals"`
}

type ChildProcess struct {
	PID  int    `json:"pid"`
	Name string `json:"name"`
}

type NetworkConnection struct {
	PID int `json:"pid"`

	LocalAddr  string `json:"local_addr"`
	RemoteAddr string `json:"remote_addr"`
	Protocol   string `json:"protocol"`
	State      string `json:"state"`
	Inode      uint64 `json:"inode"`
}

type SocketRef struct {
	PID   int    `json:"pid"`
	Inode uint64 `json:"inode"`
}

type OpenFile struct {
	Path   string `json:"path"`
	Inode  uint64 `json:"inode"`
	Access string `json:"access"`
}

type GraphicalSignal struct {
	ProcessID  int    `json:"process_id"`
	CmdLine    string `json:"cmd_line"`
	HasInputFD bool   `json:"has_input_fd"`
	SuspReason string `json:"susp_reason"`
}

type ProcessesResponse struct {
	Processes []ProcessInfo `json:"processes"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
