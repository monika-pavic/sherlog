package main

import (
	"fmt"
	"sherlog/detector/lsof"
	"sherlog/detector/psinfo"
	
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
	results, err := lsof.Scan(checker)
	if err != nil {
		fmt.Print("blöd")
	}

fmt.Printf("%#v\n", psinfo.GenerateProcessInfos(results))

}
