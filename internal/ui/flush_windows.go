package ui

import "golang.org/x/sys/windows"

// flushInput discards unread terminal input.
func flushInput(fd int) error {
	return windows.FlushConsoleInputBuffer(windows.Handle(fd))
}
