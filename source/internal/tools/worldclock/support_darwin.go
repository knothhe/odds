//go:build darwin

package worldclock

import (
	"strconv"
	"strings"
	"syscall"
)

// widgetsSupported reports whether this Mac can show the widget, which needs
// macOS 14.
func widgetsSupported() bool {
	version, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return true
	}
	major, _, _ := strings.Cut(version, ".")
	n, err := strconv.Atoi(major)
	return err != nil || n >= 14
}
