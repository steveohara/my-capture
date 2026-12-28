//go:build !darwin && !windows

// Package ui: awake_other.go is the counterpart of awake_darwin.go and
// awake_windows.go for platforms that are not supported targets (for example
// Linux, which is only built for development).
package ui

// keepAwake does nothing on this platform.
func keepAwake(_ bool) error { return nil }
