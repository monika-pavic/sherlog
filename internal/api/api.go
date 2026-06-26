package api

import (
	"fmt"
	"os"
)

func DefaultSocketPath() string {
	return fmt.Sprintf("/tmp/sherlog-%d.sock", os.Getuid())
}
