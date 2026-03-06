package main

import (
	"fmt"
	"hot-reload-engine/internal/cli"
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
}
