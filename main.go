package main

import (
	"fmt"
	"hot-reload-engine/internal/cli"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cf := cli.NewCmdFlags()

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

	fmt.Println(">> Reloader is running. Press Ctrl+C to stop.")

	<-sig
	fmt.Println("\n>> Shutting down...")
	cf.Kill()
}
