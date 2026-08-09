package logger

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type Logger struct {
	debugLog *log.Logger
	infoLog  *log.Logger
	warnLog  *log.Logger
	errorLog *log.Logger
}

var AppLogger *Logger

func Init(cfg *LoggerConfig) error {
	var output io.Writer

	if cfg.Output == "file" || cfg.Output == "both" {
		dir := filepath.Dir(cfg.FilePath)
		if dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
	}

	// Determine output destination
	switch cfg.Output {
	case "file":
		file, err := os.OpenFile(cfg.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return err
		}
		output = file
	case "console":
		output = os.Stdout
	case "both":
		file, err := os.OpenFile(cfg.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			output = os.Stdout
			break
		}
		output = io.MultiWriter(os.Stdout, file)
	default:
		output = os.Stdout
	}

	AppLogger = &Logger{
		debugLog: createLoggerOnLevel(output, cfg.Level, "[DEBUG] "),
		infoLog:  createLoggerOnLevel(output, cfg.Level, "[INFO] "),
		warnLog:  createLoggerOnLevel(output, cfg.Level, "[WARN] "),
		errorLog: createLoggerOnLevel(output, cfg.Level, "[ERROR] "),
	}

	return nil
}

func createLoggerOnLevel(output io.Writer, cfgLevel string, level string) *log.Logger {
	switch level {
	case "[DEBUG] ":
		if cfgLevel == "debug" {
			return log.New(output, level, log.LstdFlags|log.Lshortfile)
		} else {
			return nil
		}
	case "[INFO] ":
		if strings.Contains("debug/info", cfgLevel) {
			return log.New(output, level, log.LstdFlags|log.Lshortfile)
		} else {
			return nil
		}
	case "[WARN] ":
		if strings.Contains("debug/info/warn", cfgLevel) {
			return log.New(output, level, log.LstdFlags|log.Lshortfile)
		} else {
			return nil
		}
	case "[ERROR] ":
		return log.New(output, level, log.LstdFlags|log.Lshortfile)
	}
	return nil
}

func (l *Logger) Debug(msg string) {
	if l.debugLog != nil {
		l.debugLog.Output(2, msg)
	}
}

func (l *Logger) Info(msg string) {
	if l.infoLog != nil {
		l.infoLog.Output(2, msg)
	}
}

func (l *Logger) Warn(msg string) {
	if l.warnLog != nil {
		l.warnLog.Output(2, msg)
	}
}

func (l *Logger) Error(msg string, err error) {
	l.errorLog.Output(2, msg+"("+err.Error()+")")
}
