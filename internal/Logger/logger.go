package Logger

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, nil))

// Logs from Hot Reload Engine
func ReloaderLog(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	coloredMsg := fmt.Sprintf("[ENGINE] %s", msg)
	logger.Info(coloredMsg)
}

// Warning Logs from the hot reload engine
func WarningLog(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	coloredMsg := fmt.Sprintf("[ENGINE] %s", msg)
	logger.Info(coloredMsg)
}

// --- Log Streamer for the Server process ---

type ServerLogger struct{}

func NewServerLogger() *ServerLogger {
	return &ServerLogger{}
}

func (l *ServerLogger) Write(p []byte) (n int, err error) {
	sc := bufio.NewScanner(strings.NewReader(string(p)))
	for sc.Scan() {
		coloredMsg := fmt.Sprintf("[SERVER] %s", sc.Text())
		logger.Info(coloredMsg)
	}
	return len(p), nil
}

type BuildLogger struct {
	PrefixColor string
}

func NewBuildLogger() *BuildLogger {
	return &BuildLogger{}
}

func (l *BuildLogger) Write(p []byte) (n int, err error) {
	sc := bufio.NewScanner(strings.NewReader(string(p)))
	for sc.Scan() {
		coloredMsg := fmt.Sprintf("[BUILD] %s", sc.Text())
		logger.Info(coloredMsg)
	}
	return len(p), nil
}
