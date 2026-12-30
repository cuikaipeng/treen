package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	_ "github.com/cuikaipeng/treen/locales"
)

func currentAppVersion() string {
	if v := strings.TrimSpace(mygo.App.Version()); v != "" {
		return v
	}
	return "dev"
}

func main() {
	if os.Getenv("GOGC") == "" {
		// Keep resident Go heap compact for a long-running desktop app.
		debug.SetGCPercent(50)
	}
	ensureDesktopPATH()
	mygo.App.SetName("Treen")
	mygo.Use(updater.Plugin)

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	statePath := os.Getenv("TREEN_STATE_PATH")
	if statePath == "" {
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
			statePath = filepath.Join(dir, "state.json")
		}
	}

	a := newApp(statePath, false)

	// Optional CLI directory argument (e.g. `treen .`).
	initialArgs := os.Args[1:]

	mygo.App.WhenReady(func() {
		if loc := a.locale.Peek(); loc != "" {
			mygo.App.SetLocale(loc)
		}
		switch a.appearance.Peek() {
		case "light":
			mygo.Theme.SetSource(mygo.ThemeLight)
		case "dark":
			mygo.Theme.SetSource(mygo.ThemeDark)
		default:
			mygo.Theme.SetSource(mygo.ThemeSystem)
		}
		a.systemDark.Set(mygo.Theme.IsDark())
		mygo.Theme.OnUpdated(func() {
			dark := mygo.Theme.IsDark()
			a.post(func() {
				a.systemDark.Set(dark)
				a.refreshDiffThemes()
			})
		})

		a.installMenu()
		a.initUpdater()

		tbStyle := mygo.TitleBarHidden
		if isMac() {
			tbStyle = mygo.TitleBarHiddenInset
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:             "Treen",
			Width:             1280,
			Height:            800,
			MinWidth:          900,
			MinHeight:         580,
			StateKey:          "main",
			TitleBarStyle:     tbStyle,
			TitleBarHeight:    44,
			HideWindowButtons: isWindows(),
			AutoHideMenuBar:   true,
			Vibrancy:          mygo.VibrancySidebar,
			BackgroundColor:   "light-dark(#e7ecf4, #0f1218)",
			Content:           ui.View(a.view),
		})
		a.mu.Lock()
		a.win = win
		a.mu.Unlock()
		a.windowMaximized.Set(win.IsMaximized())
		a.windowFullScreen.Set(win.IsFullScreen())
		win.OnMaximize(func() { a.post(func() { a.windowMaximized.Set(true) }) })
		win.OnUnmaximize(func() { a.post(func() { a.windowMaximized.Set(false) }) })
		win.OnEnterFullScreen(func() { a.post(func() { a.windowFullScreen.Set(true) }) })
		win.OnLeaveFullScreen(func() { a.post(func() { a.windowFullScreen.Set(false) }) })
		a.syncWindowMaterial()
		win.OnFocus(a.onWindowActivated)
		win.OnRestore(a.onWindowActivated)
		win.OnShow(a.onWindowShown)
		win.OnMinimize(a.onWindowHidden)
		win.OnHide(a.onWindowHidden)

		for _, arg := range initialArgs {
			if info, err := os.Stat(arg); err == nil && info.IsDir() {
				_ = a.addRepoPath(arg)
			}
		}
		a.start()
	})

	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		a.mu.Lock()
		w := a.win
		a.mu.Unlock()
		if w != nil {
			w.Show()
			w.Focus()
		}
		for _, arg := range args {
			p := arg
			if !filepath.IsAbs(p) && workingDir != "" {
				p = filepath.Join(workingDir, p)
			}
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				_ = a.addRepoPath(p)
			}
		}
	})

	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.stopWatcher()
		a.stopAutoFetch()
		a.cancelDeviceFlow()
		a.saveState()
	})

	mygo.App.OnMemoryWarning(func() {
		a.post(func() { a.trimIdleMemory(true) })
	})

	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			a.mu.Lock()
			w := a.win
			a.mu.Unlock()
			if w != nil {
				w.Show()
			}
		}
		a.onWindowActivated()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
