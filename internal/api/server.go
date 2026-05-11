package api

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

func ListenAndServe(socketPath string) error {
	if socketPath == "" {
		socketPath = DefaultSocketPath
	}

	if err := removeStaleSocket(socketPath); err != nil {
		return err
	}

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("listen on unix socket: %w", err)
	}
	defer listener.Close()
	defer os.Remove(socketPath)

	for {
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("accept connection: %w", err)
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	request, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		writeJSON(conn, ErrorResponse{Error: "failed to read request"})
		return
	}

	response, err := handleRequest(strings.TrimSpace(request))
	if err != nil {
		writeJSON(conn, ErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(conn, response)
}

func handleRequest(request string) (any, error) {
	switch request {
	case "GET /processes":
		return ProcessesResponse{Processes: DummyProcesses()}, nil
	default:
		return nil, errors.New("unknown request")
	}
}

func writeJSON(conn net.Conn, response any) {
	encoder := json.NewEncoder(conn)
	_ = encoder.Encode(response)
}

func removeStaleSocket(socketPath string) error {
	info, err := os.Lstat(socketPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("check socket path: %w", err)
	}
	if info.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("%s exists and is not a unix socket", socketPath)
	}
	if err := os.Remove(socketPath); err != nil {
		return fmt.Errorf("remove old socket: %w", err)
	}
	return nil
}
