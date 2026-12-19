//go:build !darwin && !linux && !windows

package ui

func flushInput(int) error { return nil }
