package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"time"
)

const socketPath = "/tmp/sherlog-notify.sock"

type Notification struct {
	Title   string `json:"Title"`
	Message string `json:"Message"`
	Icon    string `json:"Icon"`
}

func main() {
	for {
		conn, err := net.Dial("unix", socketPath)
		if err != nil {
			fmt.Println("Waiting for Sherlog...")
			time.Sleep(time.Second)
			continue
		}

		fmt.Println("Connected to Sherlog.")

		scanner := bufio.NewScanner(conn)

		for scanner.Scan() {
			var notification Notification

			err := json.Unmarshal(scanner.Bytes(), &notification)
			if err != nil {
				fmt.Println("Invalid notification:", err)
				continue
			}
			fmt.Println("Received notification:", notification.Title, "-", notification.Message)

			cmd := exec.Command(
				"notify-send",
				"-a", "sherlog",
				//"-i", notification.Icon,
				notification.Title,
				notification.Message,
			)

			if err := cmd.Run(); err != nil {
				fmt.Println("notify-send:", err)
			}
		}

		conn.Close()
		fmt.Println("Disconnected.")
		time.Sleep(time.Second)
	}
}
