package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

func main() {
	socketPath := flag.String("socket", api.DefaultSocketPath(), "Unix socket path")
	flag.Parse()

	conn, err := net.Dial("unix", *socketPath) //stellt eine Verbindung zum Unix-Socket her
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close() //schließt die Verbindung zum Socket

	if _, err := fmt.Fprintln(conn, "GET /processes"); err != nil {
		log.Fatal(err)
	}

	response, err := io.ReadAll(conn)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print(string(response))
}
