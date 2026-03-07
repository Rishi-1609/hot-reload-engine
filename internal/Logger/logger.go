package Logger

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Cyan   = "\033[36m"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, nil))

// Logs from Hot Reload Engine
func ReloaderLog(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	coloredMsg := fmt.Sprintf("%s[ENGINE]%s %s\n", Blue, Reset, msg)
	logger.Info(coloredMsg)
}

// Warning Logs from the hot reload engine
func WarningLog(format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	coloredMsg := fmt.Sprintf("%s[ENGINE]%s %s\n", Red, Reset, msg)
	logger.Info(coloredMsg)
}

// --- Log Streamer for the Server process ---

type ServerLogger struct {
	PrefixColor string
}

func NewServerLogger() *ServerLogger {
	return &ServerLogger{PrefixColor: Green}
}

func (l *ServerLogger) Write(p []byte) (n int, err error) {
	sc := bufio.NewScanner(strings.NewReader(string(p)))
	for sc.Scan() {
		coloredMsg := fmt.Sprintf("%s[SERVER]%s %s\n", l.PrefixColor, Reset, sc.Text())
		logger.Info(coloredMsg)
	}
	return len(p), nil
}

type BuildLogger struct {
	PrefixColor string
}

func NewBuildLogger() *BuildLogger {
	return &BuildLogger{PrefixColor: Yellow}
}

func (l *BuildLogger) Write(p []byte) (n int, err error) {
	sc := bufio.NewScanner(strings.NewReader(string(p)))
	for sc.Scan() {
		coloredMsg := fmt.Sprintf("%s[BUILD]%s %s\n", l.PrefixColor, Reset, sc.Text())
		logger.Info(coloredMsg)
	}
	return len(p), nil
}
