package detector

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"kds/model"
)

// ProcessDetector finds processes that currently hold input device files open.
type ProcessDetector struct {
	DevicePattern string
}

// NewProcessDetector builds a detector for device files matching a glob pattern.
func NewProcessDetector(devicePattern string) *ProcessDetector {
	return &ProcessDetector{DevicePattern: devicePattern}
}

// Name returns the detector identifier used in output rows.
func (d *ProcessDetector) Name() string {
	return "ProcessDetector"
}

// Detect finds matching device files and resolves open-process lines for each.
func (d *ProcessDetector) Detect() ([]model.Result, error) {
	// Expand the configured glob pattern (for example /dev/input/event*).
	devices, err := filepath.Glob(d.DevicePattern)
	if err != nil {
		return nil, fmt.Errorf("glob devices: %w", err)
	}

	results := make([]model.Result, 0)
	for _, dev := range devices {
		// Query lsof for each device so we can map device -> process output.
		lines, err := getProcessesUsingDevice(dev)
		if err != nil {
			// Continue so one failing device does not stop the full scan.
			results = append(results, model.Result{
				Detector: d.Name(),
				Target:   dev,
				Details:  fmt.Sprintf("error reading processes: %v", err),
			})
			continue
		}

		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				continue
			}

			// Keep one normalized result entry per non-empty lsof output line.
			results = append(results, model.Result{
				Detector: d.Name(),
				Target:   dev,
				Details:  line,
			})
		}
	}

	return results, nil
}

// getProcessesUsingDevice runs lsof and returns data lines without the header.
func getProcessesUsingDevice(device string) ([]string, error) {
	cmd := exec.Command("lsof", device)
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) <= 1 {
		return nil, nil
	}

	// Skip the first row because it contains lsof column titles.
	return lines[1:], nil
}
