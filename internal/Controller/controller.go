package Controller

import (
	"fmt"
	"hot-reload-engine/internal/CLI_Parser"
	"hot-reload-engine/internal/File_Watcher"
	"hot-reload-engine/internal/Logger"
	"os"
	"os/signal"
	"syscall"
)

type HotReloader struct {
	Flags *CLI_Parser.CmdFlags
}

func NewHotReloader() *HotReloader {
	return &HotReloader{
		Flags: CLI_Parser.NewCmdFlags(),
	}
}

func (hr *HotReloader) handleSignal() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	<-sig
	fmt.Println()

	Logger.ReloaderLog("Shutting down...")
	hr.Flags.Kill()
	Logger.ReloaderLog("All processes terminated.")
}

func (hr *HotReloader) Start() {
	Logger.ReloaderLog("Starting Hot Reload Engine...")

	if err := hr.Flags.RunBuild(); err != nil {
		Logger.WarningLog("Initial build failed: %v", err)
		return
	}

	if cmd := hr.Flags.RunExec(); cmd == nil {
		Logger.WarningLog("Initial execution failed.")
		return
	}

	go File_Watcher.Watch(hr.Flags)

	Logger.ReloaderLog("Watching for changes. Press Ctrl+C to stop.")

	hr.handleSignal()
}
