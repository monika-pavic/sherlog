package tui

// Lädt Prozessdaten und sendet Whitelist-Anfragen über den lokalen Unix-Socket.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/api"
)

type processResultMsg struct {
	response  api.ProcessesResponse
	err       error
	connected bool
	status    string
}

func fetchProcessesCmd(socketPath string) tea.Cmd {
	return func() tea.Msg {
		conn, err := dialAPISocket(socketPath)
		if err != nil {
			return processResultMsg{err: err, status: "offline: api socket unavailable"}
		}
		defer conn.Close()

		if _, err := fmt.Fprintln(conn, "GET /processes"); err != nil {
			return processResultMsg{err: err, status: "offline: request failed"}
		}

		payload, err := io.ReadAll(conn)
		if err != nil {
			return processResultMsg{err: err, status: "offline: response failed"}
		}

		var response struct {
			Candidates []api.ProcessCandidate `json:"candidates"`
			Error      string                 `json:"error"`
		}
		if err := json.Unmarshal(payload, &response); err != nil {
			return processResultMsg{err: err, status: "offline: invalid api response"}
		}
		if response.Error != "" {
			return processResultMsg{err: errors.New(response.Error), status: "offline: api reported error"}
		}

		return processResultMsg{
			response:  api.ProcessesResponse{Candidates: response.Candidates},
			connected: true,
			status:    fmt.Sprintf("live: %d candidate(s)", len(response.Candidates)),
		}
	}
}

func dialAPISocket(primaryPath string) (net.Conn, error) {
	paths := []string{primaryPath}
	const rootSocketPath = "/tmp/sherlog-0.sock"
	if primaryPath != rootSocketPath {
		paths = append(paths, rootSocketPath)
	}

	attempts := make([]string, 0, len(paths))
	for _, path := range paths {
		conn, err := net.Dial("unix", path)
		if err == nil {
			return conn, nil
		}
		attempts = append(attempts, fmt.Sprintf("%s (%v)", path, err))
	}

	return nil, errors.New(strings.Join(attempts, "; "))
}

func sendWhitelistRequest(socketPath string, processName string) {
	conn, err := dialAPISocket(socketPath)
	if err != nil {
		return
	}
	defer conn.Close()
	fmt.Fprintln(conn, "POST /whitelist "+processName)
}
