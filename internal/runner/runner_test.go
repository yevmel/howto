package runner

import (
	"slices"
	"testing"
)

func TestShellArgs(t *testing.T) {
	tests := []struct {
		shell       string
		interactive bool
		want        []string
	}{
		{"/bin/zsh", false, []string{"/bin/zsh", "-c", "x"}},
		{"/bin/zsh", true, []string{"/bin/zsh", "-i", "-c", "x"}},
		{"pwsh", false, []string{"pwsh", "-NoProfile", "-Command", "x" + powerShellExit}},
		{"PowerShell.EXE", true, []string{"PowerShell.EXE", "-Command", "x" + powerShellExit}},
	}
	for _, tt := range tests {
		if got := shellArgs(tt.shell, "x", tt.interactive); !slices.Equal(got, tt.want) {
			t.Errorf("shellArgs(%q, interactive=%v) = %q, want %q", tt.shell, tt.interactive, got, tt.want)
		}
	}
}

func TestRunMissingShell(t *testing.T) {
	if _, err := Run("/nonexistent/shell", "true", Options{}); err == nil {
		t.Error("expected an error for a missing shell")
	}
}
