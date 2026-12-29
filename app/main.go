// Moissanite Tuner offers the system's tweaks and scripts, read from a
// configuration in yafti's format, to run in a terminal or to switch on
// and off. A game controller drives it as well as the mouse and the
// keyboard. Its window is kiriGO's (libchiyuki), in Plasma's colors.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/kde"
)

// systemConfig is where the system keeps the configuration, as Bazzite
// keeps yafti's.
const systemConfig = "/usr/share/yafti/yafti.yml"

// defaultConfig is the configuration read without an argument: the user's
// (~/.config/moissanite-tuner/yafti.yml) where there is one, else the
// system's.
func defaultConfig() string {
	user := filepath.Join(filepath.Dir(stateFile()), "yafti.yml")
	if _, err := os.Stat(user); err == nil {
		return user
	}
	return systemConfig
}

func main() {
	flag.Parse()
	path := defaultConfig()
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	// the app's group in chiyukiappsrc ([App][moissanite-tuner]) chooses
	// from the first window: born opaque or see-through as it says
	kde.SetAppID(appID)
	a := newApp(path)
	mygo.App.WhenReady(func() {
		a.startup = mygo.App.OpenAtLogin()
		w := a.k.NewWindow(mygo.WindowOptions{
			Title:     "Moissanite Tuner",
			Width:     980,
			Height:    660,
			MinWidth:  420,
			MinHeight: 420,
			StateKey:  "main",
		})
		// Redraw as Plasma's settings change: colors, style, the buttons.
		kde.Watch(context.Background(), func(kde.Settings) { mygo.RunOnMain(a.invalidate) })
		a.focused.Store(w.IsFocused())
		w.OnFocus(func() {
			a.focused.Store(true)
			a.refreshStatuses()
			w.Invalidate()
		})
		w.OnBlur(func() { a.focused.Store(false) })
		a.refreshStatuses()
		go a.pollPads()
	})
	mygo.App.OnSecondInstance(func([]string, string) {
		if w := a.k.Window; w != nil {
			w.Show()
			w.Focus()
		}
	})
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
