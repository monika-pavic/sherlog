package api

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/store"
)

type CandidateProvider func() []candidates.ICandidate

var (
	providerMu        sync.RWMutex
	candidateProvider CandidateProvider
)

// RegisterCandidateProvider sets the callback used by GET /processes to fetch
// the current in-memory candidate snapshot from the core runtime.
func RegisterCandidateProvider(provider CandidateProvider) {
	providerMu.Lock()
	defer providerMu.Unlock()
	candidateProvider = provider
}

func ListenAndServe(socketPath string) error { //Startet den Server und hört auf eingehende Verbindungen
	if socketPath == "" {
		socketPath = DefaultSocketPath()
	}

	if err := removeStaleSocket(socketPath); err != nil {
		return err
	}

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("listen on unix socket: %w", err)
	}
	if err := os.Chmod(socketPath, 0o666); err != nil {
		listener.Close()
		return fmt.Errorf("set socket permissions: %w", err)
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

func handleConnection(conn net.Conn) { //verarbeitet die eingehende Verbindung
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
		providerMu.RLock()
		provider := candidateProvider
		providerMu.RUnlock()
		if provider == nil {
			return ProcessesResponse{}, nil
		}
		return BuildProcessesResponseFromCandidates(provider()), nil
	default:
		if strings.HasPrefix(request, "POST /whitelist ") {
			name := strings.TrimPrefix(request, "POST /whitelist ")
			store.GlobalWhitelist.Add(name)
			return map[string]string{"status": "ok"}, nil
		}
		if strings.HasPrefix(request, "DELETE /whitelist ") {
			name := strings.TrimPrefix(request, "DELETE /whitelist ")
			store.GlobalWhitelist.Remove(name)
			return map[string]string{"status": "ok"}, nil
		}
		if request == "GET /whitelist" {
			names := store.GlobalWhitelist.List()
			return map[string][]string{"entries": names}, nil
		}
		return nil, errors.New("unknown request")
	}
}

func writeJSON(conn net.Conn, response any) { //Hier wird die Antwort als JSON zurückgegeben
	encoder := json.NewEncoder(conn)
	_ = encoder.Encode(response)
}

func removeStaleSocket(socketPath string) error { //Überprüft, ob der Socket-Pfad bereits existiert und entfernt ihn, wenn er eine veraltete Socket-Datei ist
	info, err := os.Lstat(socketPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("check socket path: %w", err)
	}
	if info.Mode()&os.ModeSocket == 0 { //so wird im Notfall keine normale Datei gelöscht
		return fmt.Errorf("%s exists and is not a unix socket", socketPath)
	}
	if err := os.Remove(socketPath); err != nil {
		return fmt.Errorf("remove old socket: %w", err)
	}
	return nil
}
