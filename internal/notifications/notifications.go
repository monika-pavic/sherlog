package notifications

import (
	"fmt"
	"net"
	"os"
	"sync"

	"encoding/json"
)

// das als coonfig parameter
const socketPath = "/tmp/sherlog-notify.sock"

type NotificationServer struct {
	clients map[net.Conn]bool
	mu      sync.Mutex
}

type Notification struct {
	Title   string
	Message string
	Icon    string
}

func NewNotificationServer() *NotificationServer {
	return &NotificationServer{
		clients: make(map[net.Conn]bool),
	}
}

func (s *NotificationServer) Start() error {
	_ = os.Remove(socketPath)

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return err
	}

	err = os.Chmod(socketPath, 0666)
	if err != nil {
		return err
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				continue
			}

			s.mu.Lock()
			s.clients[conn] = true
			s.mu.Unlock()

			fmt.Println("Client connected")
		}
	}()

	return nil
}
func (s *NotificationServer) SendNotification(title string, message string, icon string) {
	notification := Notification{
		Title:   title,
		Message: message,
		Icon:    icon,
	}

	payload, err := json.Marshal(notification)
	if err != nil {
		fmt.Println(err)
		return
	}

	payload = append(payload, '\n')

	s.mu.Lock()
	defer s.mu.Unlock()

	for conn := range s.clients {
		_, err := conn.Write(payload)
		if err != nil {
			conn.Close()
			delete(s.clients, conn)
		}
	}
}
