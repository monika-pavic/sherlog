package types

type KernelModuleResult struct {
	ModuleName string
}

type DisplayEventResult struct {
	PID int
	// Implement more fields as needed
}

type EventFilesResult struct {
	PID        int 
	EventFiles []string
}
