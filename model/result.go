package model

// Result is one normalized output row from any detector.
type Result struct {
	// Detector is the source detector name (for example ProcessDetector).
	Detector string
	// Target is the scanned subject (for example a file path or host).
	Target   string
	// Details stores detector-specific payload in human-readable form.
	Details  string
}
