package main

import (
	"fmt"
	"log"
	"time"
	"sherlog/detector/lsof"
)

func main() {
	// 1. Events EINMAL laden
	events := lsof.ListEvents("/dev/input")

	// 2. In ein Set umwandeln (für schnellen Lookup)
	eventSet := make(map[string]struct{}, len(events))
	for _, e := range events {
		eventSet[e] = struct{}{}
	}

	// 3. Checker definieren (Closure greift auf eventSet zu)
	checker := func(path string) bool {
		_, ok := eventSet[path]
		return ok
	}

	// 4. Scan ausführen
	ticker := time.NewTicker(10* time.Second) // Läuft durchgehend, alle 10 sek wird geprinted
	defer ticker.Stop()

    for t := range ticker.C {
            log.Printf("Tick at: %v\n", t.UTC())
				results, err := lsof.Scan(checker)
	if err != nil {
		log.Println("Fehler beim Scan:", err)
		continue
	}

	// 5. Ergebnisse ausgeben
	for file, pids := range results {
		fmt.Printf("Datei: %s\n", file)
		fmt.Printf("Verwendet von PIDs: %v\n\n", pids)
	}   
    }
}