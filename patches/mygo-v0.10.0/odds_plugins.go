package main

// Added to the private MyGo copy by scripts/mygo_patch.py; never built from
// this directory. It embeds the odds app extensions (widgets) in
// Contents/PlugIns and signs each with its own entitlements.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// oddsPlugInsEnv names a directory of app extensions, each <name>.appex
// with <name>.entitlements beside it. Unset, a build embeds none.
const oddsPlugInsEnv = "ODDS_MYGO_PLUGINS"

func oddsPlugIns() ([]string, error) {
	dir := os.Getenv(oddsPlugInsEnv)
	if dir == "" {
		return nil, nil
	}
	list, err := filepath.Glob(filepath.Join(dir, "*.appex"))
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("%s holds no app extensions: %s", oddsPlugInsEnv, dir)
	}
	for _, appex := range list {
		if _, err := os.Stat(oddsPlugInEntitlements(appex)); err != nil {
			return nil, fmt.Errorf("app extension %s has no entitlements: %w", filepath.Base(appex), err)
		}
	}
	slices.Sort(list)
	return list, nil
}

func oddsPlugInEntitlements(appex string) string {
	return strings.TrimSuffix(appex, ".appex") + ".entitlements"
}

func installOddsPlugIns(app string) error {
	list, err := oddsPlugIns()
	if err != nil || len(list) == 0 {
		return err
	}
	dir := filepath.Join(app, "Contents", "PlugIns")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, appex := range list {
		if err := copyPath(appex, filepath.Join(dir, filepath.Base(appex))); err != nil {
			return err
		}
	}
	return nil
}

// signOddsPlugIns runs after the app's --deep signature, which gives nested
// code none of its own entitlements: it signs each extension with its
// entitlements, then seals the app around them again without --deep.
func signOddsPlugIns(app, identity, entitlements string, production bool) error {
	list, err := oddsPlugIns()
	if err != nil || len(list) == 0 {
		return err
	}
	for _, appex := range list {
		name := filepath.Base(appex)
		args := nestedCodesignArgs(identity, oddsPlugInEntitlements(appex), production)
		if out, err := signCode(name, identity, append(args, filepath.Join(app, "Contents", "PlugIns", name))...); err != nil {
			return fmt.Errorf("codesign %s: %v\n%s", name, err, out)
		}
	}
	args := slices.DeleteFunc(codesignArgs(app, identity, entitlements, production), func(arg string) bool { return arg == "--deep" })
	if out, err := signCode(filepath.Base(app), identity, args...); err != nil {
		return fmt.Errorf("codesign %s: %v\n%s", filepath.Base(app), err, out)
	}
	return nil
}
