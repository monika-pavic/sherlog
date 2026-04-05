package main

import (
	"fmt"

	"kds/detector"
	"kds/model"
)

// runnableDetector defines the minimal behavior every detector must implement.
// main only depends on this contract and not on concrete detector types.
type runnableDetector interface {
	Name() string
	Detect() ([]model.Result, error)
}

// main wires detectors together and prints their normalized results.
func main() {
	fmt.Println("Running detectors...\n")

	// Register all detectors that should run in this session.
	detectors := []runnableDetector{
		detector.NewProcessDetector("/dev/input/event*"),
		detector.NewFileDetector("/dev/input/event*"),
		detector.NewNetworkDetector(),
	}

	// Execute every detector and render results in a consistent output format.
	for _, d := range detectors {
		fmt.Printf("== %s ==\n", d.Name())

		results, err := d.Detect()
		if err != nil {
			// A failing detector should not stop the others.
			fmt.Printf("Error: %v\n\n", err)
			continue
		}

		if len(results) == 0 {
			// Explicitly show empty output for better CLI feedback.
			fmt.Println("No results.\n")
			continue
		}

		// Print each normalized result row.
		for _, r := range results {
			fmt.Printf("- [%s] %s -> %s\n", r.Detector, r.Target, r.Details)
		}

		fmt.Println()
	}
}
