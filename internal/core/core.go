package core

import (
	"log"
)

func RunSherlog() {
	log.Println("Starting Sherlog...")

	results, err := DetectSuspiciousProcesses("/dev/input")
	if err != nil {
		log.Println("Error running detector:", err)
		return
	}

	log.Printf("Detector found %d suspicious processes", len(results))
	for _, result := range results {
		log.Printf(
			"Suspicious process: pid=%d name=%s risk=%d eventFiles=%v",
			result.PID,
			result.Name,
			result.RiskScore,
			result.EventFiles,
		)
	}
}
