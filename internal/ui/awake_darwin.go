//go:build darwin

// Package ui: awake_darwin.go keeps a Mac from dimming the display, starting
// the screen saver or locking the screen while the picture is full screen.
//
// WHY IT IS NEEDED
// A capture device is watched, not typed on, so the computer sees no keyboard
// or mouse activity and treats it as idle. macOS only stays awake for programs
// that ask for it with a power assertion, which is what video players do.
//
// HOW IT WORKS
// keepAwake takes a "prevent user idle display sleep" assertion from IOKit and
// releases it again when asked. The assertion also stops idle system sleep and
// the screen saver. If the program exits or crashes macOS drops the assertion
// by itself, so the Mac can never be left unable to sleep.
package ui

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation

#include <IOKit/pwr_mgt/IOPMLib.h>
#include <stdlib.h>

// sleepAssertion is the held assertion, or 0 when none is held. It is only
// touched from the Fyne main thread.
static IOPMAssertionID sleepAssertion = 0;

// holdAwake takes the assertion, naming reason in Activity Monitor and in
// "pmset -g assertions". It returns the IOKit status code, 0 on success.
static int holdAwake(const char* reason) {
	if (sleepAssertion != 0) {
		return 0; // already held
	}
	CFStringRef name = CFStringCreateWithCString(kCFAllocatorDefault, reason, kCFStringEncodingUTF8);
	IOReturn rc = IOPMAssertionCreateWithName(kIOPMAssertPreventUserIdleDisplaySleep,
		kIOPMAssertionLevelOn, name, &sleepAssertion);
	CFRelease(name);
	if (rc != kIOReturnSuccess) {
		sleepAssertion = 0;
	}
	return (int)rc;
}

// releaseAwake gives the assertion back. It does nothing when none is held.
static void releaseAwake(void) {
	if (sleepAssertion != 0) {
		IOPMAssertionRelease(sleepAssertion);
		sleepAssertion = 0;
	}
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// keepAwake stops the display sleeping and the screen locking from lack of
// activity when on is true, and allows it again when on is false. Calling it
// twice with the same value is harmless. It must be called from the Fyne main
// thread.
func keepAwake(on bool) error {
	if !on {
		C.releaseAwake()
		return nil
	}
	reason := C.CString("My Capture is showing video full screen")
	defer C.free(unsafe.Pointer(reason))
	if rc := C.holdAwake(reason); rc != 0 {
		return fmt.Errorf("create power assertion: IOKit error 0x%x", uint32(rc))
	}
	return nil
}
