package api

type ProcessInfo struct {
	PID        int      `json:"pid"`
	Name       string   `json:"name"`
	State      string   `json:"state"`
	Cmdline    string   `json:"cmdline"`
	EventFiles []string `json:"event_files"`
	RiskScore  int      `json:"risk_score"`
}

type ProcessesResponse struct {
	Processes []ProcessInfo `json:"processes"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
