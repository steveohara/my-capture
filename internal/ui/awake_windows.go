//go:build windows

// Package ui: awake_windows.go keeps a Windows PC from dimming the display,
// starting the screen saver or locking the screen while the picture is full
// screen.
//
// WHY IT IS NEEDED
// A capture device is watched, not typed on, so Windows sees no keyboard or
// mouse activity and treats the PC as idle. Programs that show video ask
// Windows to stay awake with SetThreadExecutionState.
//
// HOW IT WORKS
// keepAwake sets ES_CONTINUOUS together with ES_DISPLAY_REQUIRED, which holds
// until it is cleared or the thread ends. The setting belongs to the calling
// thread, so keepAwake must always be called from the same thread. The Fyne
// callbacks all run on the one main thread, which satisfies that.
package ui

import (
	"fmt"
	"syscall"
)

const (
	// esContinuous makes the other flags stay in force until changed, instead
	// of only resetting the idle timer once.
	esContinuous = 0x80000000

	// esSystemRequired stops the PC going to sleep from inactivity.
	esSystemRequired = 0x00000001

	// esDisplayRequired stops the display being switched off, and so the
	// screen saver and the lock screen timeout from starting.
	esDisplayRequired = 0x00000002
)

// setThreadExecutionState is the kernel32 function of the same name.
var setThreadExecutionState = syscall.NewLazyDLL("kernel32.dll").NewProc("SetThreadExecutionState")

// keepAwake stops the display sleeping and the screen locking from lack of
// activity when on is true, and allows it again when on is false. Calling it
// twice with the same value is harmless. It must be called from the Fyne main
// thread.
func keepAwake(on bool) error {
	flags := uintptr(esContinuous)
	if on {
		flags |= esSystemRequired | esDisplayRequired
	}
	// The call returns the previous state, or 0 on failure.
	if r, _, err := setThreadExecutionState.Call(flags); r == 0 {
		return fmt.Errorf("SetThreadExecutionState: %w", err)
	}
	return nil
}
