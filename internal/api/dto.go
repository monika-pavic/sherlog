package api

import (
	"sync"
)

const (
	CandidateTypeInput     = "dev/input"
	CandidateTypeKernel    = "kernel"
	CandidateTypeGraphical = "graphical"
)

type GeneralProcessInfo struct {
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
}

type ProcessCandidate struct {
	Type    string             `json:"type"`
	Score   int                `json:"score"`
	Process GeneralProcessInfo `json:"process"`
	Signals []SignalFinding    `json:"signals,omitempty"`

	DevInput  *DevInputEvidence  `json:"dev_input,omitempty"`
	Kernel    *KernelEvidence    `json:"kernel,omitempty"`
	Graphical *GraphicalEvidence `json:"graphical,omitempty"`
}

type SignalFinding struct {
	Name     string   `json:"name"`
	Severity string   `json:"severity"`
	Target   string   `json:"target"`
	Evidence []string `json:"evidence,omitempty"`
}

type DevInputEvidence struct {
	EventFiles         []string            `json:"event_files,omitempty"`
	OpenFiles          []OpenFile          `json:"open_files,omitempty"`
	NetworkConnections []NetworkConnection `json:"network_connections,omitempty"`
	SocketRefs         []SocketRef         `json:"socket_refs,omitempty"`
}

type KernelEvidence struct {
	ModuleName    string `json:"module_name,omitempty"`
	State         string `json:"state,omitempty"`
	Active        bool   `json:"active"`
	RegisterTime  int64  `json:"register_time,omitempty"`
	Hook          string `json:"hook,omitempty"`           // Point where the module listens/hooks into the system.
	MemoryAddress string `json:"memory_address,omitempty"` // Memory address where the module is loaded.
}

type GraphicalEvidence struct {
	windowPids  []int	`json:"window_pids,omitempty"`
	x11Pids     *[]int	`json:"x11_pids,omitempty"`
	ebpfRunning bool	`json:"ebpf_running,omitempty"`
	ebpfMu      sync.Mutex	`json:"ebpf_mu,omitempty"`

	NetworkConnections []NetworkConnection `json:"network_connections,omitempty"`
	SocketRefs         []SocketRef         `json:"socket_refs,omitempty"`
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

type ProcessesResponse struct {
	Candidates []ProcessCandidate `json:"candidates"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
