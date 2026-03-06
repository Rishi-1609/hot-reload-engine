package cli

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type CmdFlags struct {
	Root  string
	Build string
	Exec  string
}

func NewCmdFlags() *CmdFlags {
	cf := CmdFlags{}

	flag.StringVar(&cf.Build, "build", "", "Build the binary file from the source code")
	flag.StringVar(&cf.Root, "root", ".", "Specify the project directory for observation")
	flag.StringVar(&cf.Exec, "exec", "", "Run the executable file")

	flag.Parse()
	return &cf
}

func (cf *CmdFlags) RunBuild() error {
	fmt.Printf("Building: %s\n", cf.Build)
	return cf.runCommand(cf.Build)
}

func (cf *CmdFlags) RunExec() *exec.Cmd {
	parts := strings.Fields(cf.Exec)
	if len(parts) == 0 {
		fmt.Println("empty command")
		return nil
	}

	head := parts[0]
	args := parts[1:]

	cmd := exec.Command(head, args...)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = cf.Root
	err := cmd.Start()
	if err != nil {
		fmt.Printf("Failed to start: %v\n", err)
		return nil
	}
	return cmd
}

func (cf *CmdFlags) runCommand(rawCmd string) error {
	parts := strings.Fields(rawCmd)
	if len(parts) == 0 {
		return fmt.Errorf("empty command")
	}

	head := parts[0]
	args := parts[1:]

	cmd := exec.Command(head, args...)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.Dir = cf.Root
	return cmd.Run()
}
