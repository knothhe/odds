//go:build darwin

// Package widgetkit asks macOS to rebuild the odds widgets after their
// settings change.
package widgetkit

import (
	"path/filepath"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

// library is built from widgets/Reload by the packaging script; runs from
// source have none, and their widgets are those of an installed build.
const library = "libOddsWidgetReload.dylib"

var (
	loadOnce sync.Once
	loadErr  error
	reload   func()
)

func load() error {
	loadOnce.Do(func() {
		dir, err := mygo.App.Path(mygo.PathResources)
		if err != nil {
			loadErr = err
			return
		}
		lib, err := purego.Dlopen(filepath.Join(dir, library), purego.RTLD_LOCAL|purego.RTLD_NOW)
		if err != nil {
			loadErr = err
			return
		}
		purego.RegisterLibFunc(&reload, lib, "odds_reload_widgets")
	})
	return loadErr
}

// ReloadAll asks WidgetKit for new timelines of every odds widget.
func ReloadAll() error {
	if err := load(); err != nil {
		return err
	}
	reload()
	return nil
}
