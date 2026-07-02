package main

import (
	"log"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/tui"
)

func main() {
	if err := tui.Run(); err != nil {
		log.Fatal(err)
	}
}
