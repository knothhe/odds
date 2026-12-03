//go:build !darwin

package worldclock

// widgetsSupported reports whether this system can show the widget: only
// macOS has it.
func widgetsSupported() bool { return false }
