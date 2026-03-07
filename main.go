package main

import (
	"fmt"
	"hot-reload-engine/internal/CLI_Parser"
	"hot-reload-engine/internal/File_Watcher"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cf := CLI_Parser.NewCmdFlags()

	err := cf.RunBuild()
	if err != nil {
		fmt.Printf("Test failed at Build: %v\n", err)
		return
	}

	cmd := cf.RunExec()
	if cmd == nil {
		fmt.Println("Test failed at exec")

		fmt.Println("Waiting for process to output")
		cmd.Wait()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	go func() {
		File_Watcher.Watch(cf)
	}()

	fmt.Println(">> Reloader is running. Press Ctrl+C to stop.")

	<-sig
	fmt.Println("\n>> Shutting down...")
	cf.Kill()
	fmt.Println(">>All processes are terminated.")
}
