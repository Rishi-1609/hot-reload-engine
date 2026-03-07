package CLI_Parser

import (
	"context"
	"flag"
	"fmt"
	"hot-reload-engine/internal/Logger"
	"os/exec"
	"strings"
	"syscall"
)

type CmdFlags struct {
	Root        string
	Build       string
	Exec        string
	active      *exec.Cmd
	cancelBuild context.CancelFunc
}

func NewCmdFlags() *CmdFlags {
	cf := CmdFlags{}

	flag.StringVar(&cf.Build, "build", "", "Build the binary file from the source code")
	flag.StringVar(&cf.Root, "root", ".", "Specify the project directory for observation")
	flag.StringVar(&cf.Exec, "exec", "", "Run the executable file")

	flag.Parse()
	return &cf
}

func (cf *CmdFlags) Kill() {
	if cf.active != nil && cf.active.Process != nil {
		Logger.ReloaderLog("Killing orphaned server process (PID: %d) 😈😈😈", cf.active.Process.Pid)
		pgid := -cf.active.Process.Pid
		syscall.Kill(pgid, syscall.SIGKILL)
		cf.active.Wait()
	}
}

func (cf *CmdFlags) RunBuild() error {
	if cf.cancelBuild != nil {
		cf.cancelBuild()
	}

	ct, cancel := context.WithCancel(context.Background())
	cf.cancelBuild = cancel

	Logger.ReloaderLog("Building: %s", cf.Build)
	return cf.runCommandContext(ct, cf.Build)
}

func (cf *CmdFlags) RunExec() *exec.Cmd {

	cf.Kill()

	parts := strings.Fields(cf.Exec)
	if len(parts) == 0 {
		Logger.WarningLog("empty exec command")
		return nil
	}

	head := parts[0]
	args := parts[1:]

	cmd := exec.Command(head, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	serverLogger := Logger.NewServerLogger()
	cmd.Stdout = serverLogger
	cmd.Stderr = serverLogger

	cmd.Dir = cf.Root
	err := cmd.Start()
	if err != nil {
		Logger.WarningLog("Failed to start server: %v\n", err)
		return nil
	}
	cf.active = cmd
	Logger.ReloaderLog("Server started successfully (PID: %d)", cmd.Process.Pid)
	return cmd
}

func (cf *CmdFlags) runCommandContext(ct context.Context, raw string) error {
	parts := strings.Fields(raw)
	if len(parts) == 0 {
		return fmt.Errorf("empty command")
	}

	head := parts[0]
	args := parts[1:]

	cmd := exec.CommandContext(ct, head, args...)

	buildLogger := Logger.NewBuildLogger()
	cmd.Stdout = buildLogger
	cmd.Stderr = buildLogger

	cmd.Dir = cf.Root
	return cmd.Run()
}
