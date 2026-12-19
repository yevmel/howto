//go:build !windows

package runner

func defaultShell() string { return "/bin/sh" }
