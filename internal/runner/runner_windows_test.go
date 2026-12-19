package runner

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunExitStatus(t *testing.T) {
	tests := []struct {
		command string
		want    int
	}{
		{"$null = 1", 0},
		{"exit 3", 3},
		{`cmd /c "exit 3"`, 3},
		{`cmd /c "exit 3" # comment`, 3},
		{`cmd /c "exit 3"; $null = 1`, 0},
		{"Get-Item nonexistent -ErrorAction SilentlyContinue", 1},
		{`if ("a b" -eq 'a b') { exit 4 }`, 4}, // quotes survive
	}
	for _, name := range []string{"pwsh", "powershell"} {
		shell, err := exec.LookPath(name)
		if err != nil {
			t.Logf("%s is not installed", name)
			continue
		}
		for _, tt := range tests {
			got, err := Run(shell, tt.command, Options{})
			if err != nil || got != tt.want {
				t.Errorf("%s: Run(%q) = %d, %v; want %d", name, tt.command, got, err, tt.want)
			}
		}
	}
}

func TestShellPath(t *testing.T) {
	for _, shell := range []string{"", "/nonexistent/shell"} {
		got := ShellPath(shell)
		name := strings.ToLower(filepath.Base(got))
		if !filepath.IsAbs(got) || (name != "pwsh.exe" && name != "powershell.exe") {
			t.Errorf("ShellPath(%q) = %q, want the path of PowerShell", shell, got)
		}
	}
	if got := ShellPath("cmd"); !strings.EqualFold(filepath.Base(got), "cmd.exe") {
		t.Errorf("got %q, want the path of cmd.exe", got)
	}
}
