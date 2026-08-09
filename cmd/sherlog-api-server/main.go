package main

import (
	"flag"
	"log"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

func main() {
	socketPath := flag.String("socket", api.DefaultSocketPath(), "Unix socket path")
	flag.Parse()

	log.Printf("Sherlog API listening on %s", *socketPath)
	if err := api.ListenAndServe(*socketPath); err != nil {
		log.Fatal(err)
	}
}
