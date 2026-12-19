// Package runner executes the confirmed command in the user's shell.
package runner

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

// ShellPath returns shell if it can be found, otherwise the default shell:
// PowerShell on Windows, /bin/sh everywhere else.
func ShellPath(shell string) string {
	if shell != "" {
		if p, err := exec.LookPath(shell); err == nil {
			return p
		}
	}
	return defaultShell()
}

// Options control how Run starts the shell.
type Options struct {
	Sudo        bool // run as root via sudo
	Interactive bool // load the shell's rc file, for functions and aliases defined there (nvm, …)
}

// powerShellExit passes on the exit status of a failed program, which -Command reduces to 1.
// It starts on a new line because the command may end in a comment.
const powerShellExit = "\nif (-not $?) { if ($LASTEXITCODE) { exit $LASTEXITCODE } else { exit 1 } }"

// shellArgs returns the command line that makes shell execute command.
// The rc file is loaded only for interactive commands, because that is slow.
func shellArgs(shell, command string, interactive bool) []string {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(shell)), ".exe")
	if name == "pwsh" || name == "powershell" {
		// PowerShell loads its profile by default, even for -Command.
		args := []string{shell}
		if !interactive {
			args = append(args, "-NoProfile")
		}
		return append(args, "-Command", command+powerShellExit)
	}
	if interactive {
		return []string{shell, "-i", "-c", command}
	}
	return []string{shell, "-c", command}
}

// Run executes command in shell, attached to the terminal, and returns its exit status.
// A command killed by a signal yields 128 + the signal number (130 for Ctrl-C).
func Run(shell, command string, opts Options) (int, error) {
	// Catch (rather than ignore) SIGINT: ignored signals stay ignored in the child,
	// caught ones are reset to the default, so Ctrl-C reaches the command only.
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt)
	defer signal.Stop(sigs)

	args := shellArgs(shell, command, opts.Interactive)
	if opts.Sudo {
		// Run the whole command line as root, not just its first word.
		args = append([]string{"sudo"}, args...)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	reclaimTerminal(os.Stdin)
	if err == nil {
		return 0, nil
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return 0, err
	}
	if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return 128 + int(ws.Signal()), nil
	}
	return exitErr.ExitCode(), nil
}
