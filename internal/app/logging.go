package app

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"logbook/internal/platform"

	wailslogger "github.com/wailsapp/wails/v2/pkg/logger"
	"gopkg.in/natefinch/lumberjack.v2"
)

func NewLogger() (*slog.Logger, wailslogger.Logger, io.Closer, error) {
	logPath, err := logPath()
	if err != nil {
		logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
		return logger, wailsSlogLogger{logger: logger}, nil, err
	}

	if err := os.MkdirAll(filepath.Dir(logPath), 0o700); err != nil {
		logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
		return logger, wailsSlogLogger{logger: logger}, nil, err
	}

	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
		return logger, wailsSlogLogger{logger: logger}, nil, err
	}
	if err := file.Close(); err != nil {
		logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
		return logger, wailsSlogLogger{logger: logger}, nil, err
	}

	rotatingLog := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    10,
		MaxBackups: 3,
		MaxAge:     14,
		Compress:   true,
	}
	logger := slog.New(slog.NewJSONHandler(rotatingLog, nil))
	return logger, wailsSlogLogger{logger: logger}, rotatingLog, nil
}

func LogPath() (string, error) {
	return logPath()
}

func logPath() (string, error) {
	return platform.LogFilePath()
}

type wailsSlogLogger struct {
	logger *slog.Logger
}

func (l wailsSlogLogger) Print(message string) {
	l.logger.Info("wails", "message", message)
}

func (l wailsSlogLogger) Trace(message string) {
	l.logger.Debug("wails", "level", "trace", "message", message)
}

func (l wailsSlogLogger) Debug(message string) {
	l.logger.Debug("wails", "message", message)
}

func (l wailsSlogLogger) Info(message string) {
	l.logger.Info("wails", "message", message)
}

func (l wailsSlogLogger) Warning(message string) {
	l.logger.Warn("wails", "message", message)
}

func (l wailsSlogLogger) Error(message string) {
	l.logger.Error("wails", "message", message)
}

func (l wailsSlogLogger) Fatal(message string) {
	l.logger.Error("wails fatal", "message", message)
	os.Exit(1)
}
