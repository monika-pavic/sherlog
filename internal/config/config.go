package config

import "gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"

type Config struct {
	Logger *logger.LoggerConfig
}

var current *Config

func Init() {
	current = &Config{
		// Default log level is "info", can be overridden by CLI flag
		Logger: logger.LoadLoggerConfig("info"),
	}

}

func Get() *Config {
	return current
}

func SetLogLevel(level string) {
	if level != "" {
		current.Logger.Level = level
	}
}