package logger

import (
	"fmt"
	"os"
	"path/filepath"
)

type LoggerConfig struct {
	Level      string `json:"level"`      // debug, info, warn, error
	Output     string `json:"output"`     // console, file, both
	FilePath   string `json:"filepath"`   // path to log file
	Format     string `json:"format"`     // json, text
	TimeFormat string `json:"timeformat"` // time format string
}

func LoadLoggerConfig(debugLevel string) *LoggerConfig {
	// possible LEVELs: debug/info/warn/error
	logDir := filepath.Join(os.TempDir(), fmt.Sprintf("sherlog-%d", os.Getuid()))
	return &LoggerConfig{
		Level:    debugLevel,
		Output:   "both",
		FilePath: filepath.Join(logDir, "app.log"),
	}
}
