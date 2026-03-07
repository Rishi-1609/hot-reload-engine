package main

import (
	"fmt"
	"hot-reload-engine/internal/CLI_Parser"
	"hot-reload-engine/internal/File_Watcher"
	"hot-reload-engine/internal/Logger"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cf := CLI_Parser.NewCmdFlags()

	Logger.ReloaderLog("Starting Hot Reload Engine...")

	err := cf.RunBuild()
	if err != nil {
		Logger.ReloaderLog("Initial build failed: %v\n", err)
		return
	}

	cmd := cf.RunExec()
	if cmd == nil {
		Logger.WarningLog("Failed to execute server.")
		cmd.Wait()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	go func() {
		File_Watcher.Watch(cf)
	}()

	Logger.ReloaderLog("Watching for changes. Press Ctrl+C to stop.")

	<-sig
	fmt.Println()
	Logger.ReloaderLog("Shutting down...")
	cf.Kill()
	Logger.ReloaderLog("All processes are terminated.")
}
