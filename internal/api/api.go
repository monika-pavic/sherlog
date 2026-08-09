package api

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const socketPathEnv = "SHERLOG_SOCKET_PATH"

func DefaultSocketPath() string {
	if configured := strings.TrimSpace(os.Getenv(socketPathEnv)); configured != "" {
		return configured
	}

	uid := os.Getuid()
	if uid == 0 {
		if sudoUID := strings.TrimSpace(os.Getenv("SUDO_UID")); sudoUID != "" {
			if parsed, err := strconv.Atoi(sudoUID); err == nil && parsed >= 0 {
				uid = parsed
			}
		}
	}

	return fmt.Sprintf("/tmp/sherlog-%d.sock", uid)
}
