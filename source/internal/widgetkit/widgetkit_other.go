//go:build !darwin

package widgetkit

import "errors"

// ReloadAll asks WidgetKit for new timelines of every odds widget.
func ReloadAll() error {
	return errors.ErrUnsupported
}
