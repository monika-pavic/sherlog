package core

import (
	"fmt"
	"log"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/scanners/input_events"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
	"strings"
	"time"
)

func Hello() {

	fmt.Println("Hello from core")
	// 1. Nur relevante Events einmal laden
	events, err := input_events.ListRelevantEvents("/dev/input")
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
		results, err := input_events.Scan(checker)
		if err != nil {
			log.Println("Fehler beim Scan:", err)
			continue
		}

		// Die Prozessdaten werden erst erzeugt, wenn wirklich Treffer vorhanden sind.
		infos := psinfo.GenerateProcessInfos(results)
		if len(infos) == 0 {
			fmt.Println("keine relevanten Prozesse gefunden")
			continue
		}

		//fmt.Printf("%#v\n", infos)

		// test pidAccess with a specific hardcoded PID (works):
		files, err := input_events.GetOpenFilesWrite([]int{1957})
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}
		fmt.Println(files)
	}
}
