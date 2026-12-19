package runner

import "os/exec"

// defaultShell prefers PowerShell 7 over the Windows PowerShell that ships with Windows.
func defaultShell() string {
	for _, name := range []string{"pwsh", "powershell"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return "powershell"
}
