package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sherlog/detector/lsof"
	"strings"
	"time"
)

const detectorResultsPath = "/tmp/sherlog-detector.json"

type detectorResult struct {
	PID        int      `json:"pid"`
	EventFiles []string `json:"event_files"`
}

func main() {

	
	// 1. Nur relevante Events einmal laden
	events, err := lsof.ListRelevantEvents("/dev/input")
	if err != nil {
		log.Fatalf("konnte relevante Events nicht laden: %v", err)
	}
	for _, e := range events {
		log.Printf("relevantes Event gefunden: %s\n", e)
	}


	// 2. In ein Set umwandeln (für schnellen Lookup)
	eventSet := make(map[string]struct{}, len(events))
	for _, e := range events {
		eventSet[e] = struct{}{}
	}

	// 3. Checker definieren (Closure greift auf eventSet zu)
	checker := func(path string) bool {
		// Einige FD-Einträge hängen nach dem Löschen noch mit "(deleted)" am Pfad.
		path = strings.TrimSuffix(path, " (deleted)")
		_, ok := eventSet[path]
		return ok
	}

	// 4. Scan ausführen
	ticker := time.NewTicker(10 * time.Second) // Läuft durchgehend, alle 10 sek wird geprinted
	defer ticker.Stop()

	for t := range ticker.C {
		log.Printf("Tick at: %v\n", t.UTC())
		// Der Scan liefert nur Prozesse, die auf die zuvor gefilterten Events zeigen.
		results, err := lsof.Scan(checker)
		if err != nil {
			log.Println("Fehler beim Scan:", err)
			continue
		}

		if len(results) == 0 {
			fmt.Println("keine relevanten Prozesse gefunden")
			_ = os.WriteFile(detectorResultsPath, []byte("[]\n"), 0o644)
			continue
		}

		payload := make([]detectorResult, 0, len(results))
		for pid, eventFiles := range results {
			payload = append(payload, detectorResult{
				PID:        pid,
				EventFiles: append([]string(nil), eventFiles...),
			})
		}

		encoded, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			log.Printf("konnte detector ergebnisse nicht serialisieren: %v", err)
			continue
		}
		tempPath := filepath.Join(filepath.Dir(detectorResultsPath), "sherlog-detector.json.tmp")
		if err := os.WriteFile(tempPath, append(encoded, '\n'), 0o644); err != nil {
			log.Printf("konnte detector ergebnisse nicht schreiben: %v", err)
			continue
		}
		if err := os.Rename(tempPath, detectorResultsPath); err != nil {
			log.Printf("konnte detector ergebnisse nicht ersetzen: %v", err)
			continue
		}

		//fmt.Printf("%#v\n", infos)

		// test pidAccess with a specific hardcoded PID (works):
		files, err := lsof.GetOpenFilesWrite([]int{1957})
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}
		fmt.Println(files)
	}
}
