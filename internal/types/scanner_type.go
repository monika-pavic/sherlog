package types

type KernelModuleResult struct {
	ModuleName string `json:"moduleName"`
}

type DisplayEventResult struct {
	PID int `json:"pid"`
	// Implement more fields as needed
}

type EventFilesResult struct {
	PID        int      `json:"pid"`
	EventFiles []string `json:"eventFiles"`
}

type Result struct {
	PID int `json:"pid"`
}
