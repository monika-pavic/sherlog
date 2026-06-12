package logger

type LoggerConfig struct {
	Level      string `json:"level"`      // debug, info, warn, error
	Output     string `json:"output"`     // console, file, both
	FilePath   string `json:"filepath"`   // path to log file
	Format     string `json:"format"`     // json, text
	TimeFormat string `json:"timeformat"` // time format string
}

func LoadLoggerConfig() *LoggerConfig {
	// possible LEVELs: debug/info/warn/error
	return &LoggerConfig{
		Level:    "info",
		Output:   "both",
		FilePath: "./logs/app.log",
	}
}
