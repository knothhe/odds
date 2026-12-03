// Package app is the odds menu bar application: it hosts the tools, binds
// their actions to global shortcuts, and owns the tray and Settings.
package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/oneo-me/onevra/source/components"

	"github.com/knothhe/odds/source/internal/buildinfo"
	"github.com/knothhe/odds/source/internal/hotkey"
	"github.com/knothhe/odds/source/internal/tool"
	"github.com/knothhe/odds/source/internal/tools/mousecenter"
	"github.com/knothhe/odds/source/internal/tools/worldclock"
	"github.com/knothhe/odds/source/internal/uicopy"
)

// Name is the application's name.
var Name = buildinfo.Name()

// Set only by the isolated native verification build; ordinary previews keep
// their stable single-instance identity.
var previewInstance string

// App owns UI state on the main thread. The writer receives immutable snapshots.
type App struct {
	path           string
	cfg            Config
	tools          []tool.Tool
	actions        []tool.Action
	shortcutErrs   map[string]string
	suspended      bool
	quitting       bool
	loginEnabled   bool
	loginErr       string
	preview        bool
	packaged       bool
	version        string
	writer         *configWriter
	saveRevision   uint64
	saving         bool
	saveErr        string
	saveCause      error
	quitBlocked    bool
	cleanupTarget  string
	updateReady    bool
	updateReason   func() string
	errMsg         string
	reportText     func() string
	reportCause    error
	readOnly       bool // the config file could not be read: never save over it
	readOnlyDetail string
	readOnlySchema int
	backedUp       bool // an invalid config file was moved aside

	tray             *mygo.Tray
	settings         *mygo.Window
	settingsState    components.SettingsState
	recorder         hotkey.Recorder
	dependenciesOpen bool
	licenseOpen      map[string]*bool
}

// registry lists the tools in the order Settings and the tray show them.
// Add new tools here.
func registry() []tool.Tool {
	return []tool.Tool{
		mousecenter.New(),
		worldclock.New(),
	}
}

// Run starts odds and returns when it quits.
func Run(preview bool, cleanupTarget string) error {
	preview = preview || buildinfo.Channel == "preview"
	if cleanupTarget != "" {
		if preview || buildinfo.Channel != "dev" || !matchesInstallation(cleanupTarget) {
			return fmt.Errorf("%s", uicopy.CleanupMismatch())
		}
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, Name)
	name := Name
	if preview {
		dir, err = os.MkdirTemp("", "odds-preview-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		name = fmt.Sprintf(uicopy.PreviewApp(), name)
		if previewInstance != "" {
			name = fmt.Sprintf(uicopy.PreviewInstanceApp(), name, previewInstance)
		}
	}
	mygo.App.SetName(name)
	mygo.App.SetLanguages("en", "zh-Hans")
	mygo.App.SetPath(mygo.PathUserData, dir)
	if cleanupTarget == "" && !mygo.App.RequestSingleInstanceLock() {
		return nil
	}

	a := &App{
		path: filepath.Join(dir, "config.json"), cfg: defaultConfig(), tools: registry(), preview: preview,
		packaged: mygo.App.IsPackaged(), version: mygo.App.Version(),
		cleanupTarget: cleanupTarget,
	}
	if cleanupTarget == "" {
		a.recorder.OnActiveChange = a.suspendShortcuts
		a.cfg, err = loadConfig(a.path)
		a.applyLanguage()
		var corrupt *corruptError
		var future *futureConfigError
		switch {
		case errors.As(err, &future):
			a.readOnly = true
			a.readOnlySchema = future.schema
		case errors.As(err, &corrupt):
			a.recoverConfig(err)
		case err != nil:
			// Unreadable: keep the file as it is and save nothing over it.
			a.readOnly = true
			a.report(uicopy.ReadSettingsFailure, err)
		}
		for _, t := range a.tools {
			a.actions = append(a.actions, t.Actions()...)
			if s := t.Settings(); s != nil {
				if raw, ok := a.cfg.Tools[t.ID()]; ok {
					if err := json.Unmarshal(raw, s); err != nil {
						a.recoverConfig(fmt.Errorf(uicopy.ToolSettingsFailure(), t.Title(), err))
					}
				}
			}
		}
	}

	mygo.Theme.SetSource(mygo.ThemeSource(a.cfg.Appearance))
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {}) // a menu bar app keeps running
	mygo.App.OnBeforeQuit(a.beforeQuit)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.writer != nil {
			a.writer.close()
		}
		mygo.GlobalShortcut.UnregisterAll()
		for _, t := range a.tools {
			if closer, ok := t.(interface{ Close() }); ok {
				closer.Close()
			}
		}
		if a.tray != nil {
			a.tray.Destroy()
		}
	})
	mygo.App.OnSecondInstance(func([]string, string) { a.openSettings() })
	var cleanupErr error
	if cleanupTarget != "" {
		mygo.App.WhenReady(func() {
			cleanupErr = clearLoginItem()
			a.quitting = true
			mygo.App.Quit()
		})
	} else {
		mygo.App.OnLocaleChanged(func(string) { a.languageChanged() })
		a.setupUpdates()
		mygo.App.WhenReady(a.start)
	}
	if err := mygo.App.Run(); err != nil {
		return err
	}
	return cleanupErr
}

func (a *App) start() {
	a.writer = newConfigWriter(func(c Config) error { return saveConfig(a.path, c) }, func(revision uint64, err error) {
		go mygo.RunOnMain(func() { a.saved(revision, err) })
	})
	a.refreshActions()
	a.registerShortcuts()
	if err := a.createTray(); err != nil {
		a.report(uicopy.TrayFailure, err)
	}
	a.refreshMenus()
	a.settingsSaved()
	if !a.cfg.Welcomed || a.tray == nil || a.preview {
		a.cfg.Welcomed = true
		a.save()
		a.openSettings()
	}
}

// recoverConfig handles a configuration file that is not valid: it moves
// the file aside so the defaults can be saved without losing it, or, when
// it cannot, keeps it and saves nothing for this run.
func (a *App) recoverConfig(cause error) {
	if a.readOnly || a.backedUp {
		return
	}
	backup, err := backupConfig(a.path, time.Now())
	if err != nil {
		a.readOnly = true
		a.report(uicopy.BackupFailure, fmt.Errorf(uicopy.BackupErrorDetail(), cause, err))
		return
	}
	a.backedUp = true
	a.report(func() string { return fmt.Sprintf(uicopy.SettingsRecovered(), backup) }, cause)
}

func (a *App) report(msg func() string, err error) {
	a.reportText, a.reportCause = msg, err
	a.errMsg = a.reportMessage()
	log.Printf("%s: %v", msg(), err)
}

func (a *App) reportMessage() string {
	if a.reportText != nil {
		return fmt.Sprintf(uicopy.ErrorDetail(), a.reportText(), a.reportCause.Error())
	}
	return a.errMsg
}

func (a *App) saveMessage() string {
	if a.saveCause != nil {
		return saveErrorMessage(a.saveCause)
	}
	return a.saveErr
}

// save writes the configuration, including every tool's settings.
func (a *App) save() {
	if a.quitting {
		return
	}
	for _, t := range a.tools {
		if s := t.Settings(); s != nil {
			raw, err := json.Marshal(s)
			if err != nil {
				a.saveCause = err
				a.saveErr = err.Error()
				return
			}
			a.cfg.Tools[t.ID()] = mergeToolSettings(a.cfg.Tools[t.ID()], raw)
		}
	}
	if a.readOnly {
		return
	}
	a.saveRevision++
	if a.writer == nil {
		// Startup and isolated tests may save before the UI service starts.
		a.saved(a.saveRevision, saveConfig(a.path, a.cfg))
		return
	}
	a.saving = true
	a.writer.submit(configWrite{revision: a.saveRevision, config: a.cfg.snapshot()})
}

func (a *App) setAppearance(v string) {
	a.cfg.Appearance = v
	mygo.Theme.SetSource(mygo.ThemeSource(v))
	a.save()
}

func (a *App) setOpenAtLogin(v bool) {
	if !a.packaged || a.preview {
		return
	}
	if err := mygo.App.SetOpenAtLogin(v); err != nil {
		a.loginErr = err.Error()
		a.loginEnabled = mygo.App.OpenAtLogin()
		return
	}
	a.loginErr = ""
	a.loginEnabled = v
	a.refreshMenus()
}
