//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
)

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	user32               = syscall.NewLazyDLL("user32.dll")
	procGetConsoleWindow = kernel32.NewProc("GetConsoleWindow")
	procIsWindowVisible  = user32.NewProc("IsWindowVisible")
	procShowWindow       = user32.NewProc("ShowWindow")
)

const swMaximize = 3

// enlargeConsoleWindow maximizes classic conhost windows and requests a larger
// grid (46x150) via VT escape sequence for Windows Terminal / ConPTY so the
// two-column dashboard and banner fit on launch.
func enlargeConsoleWindow() {
	hwnd, _, _ := procGetConsoleWindow.Call()
	if hwnd != 0 {
		visible, _, _ := procIsWindowVisible.Call(hwnd)
		if visible != 0 {
			_, _, _ = procShowWindow.Call(hwnd, swMaximize)
		}
	}
	if fi, err := os.Stdout.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		_, _ = fmt.Fprint(os.Stdout, "\x1b[8;46;150t")
	}
}
