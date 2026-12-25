// Moissanite Tuner offers the system's tweaks and scripts, read from a
// configuration in yafti's format, to run in a terminal or to switch on
// and off. A game controller drives it as well as the mouse and the
// keyboard. It shares SiC-tty's look.
package main

import (
	"flag"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// defaultConfig is where the system keeps the configuration, as Bazzite
// keeps yafti's.
const defaultConfig = "/usr/share/yafti/yafti.yml"

func main() {
	flag.Parse()
	path := defaultConfig
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := newApp(path)
	mygo.App.WhenReady(func() {
		a.startup = mygo.App.OpenAtLogin()
		a.win = newWindow(mygo.WindowOptions{
			Title:     "Moissanite Tuner",
			Width:     920,
			Height:    640,
			MinWidth:  620,
			MinHeight: 420,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.square = a.win.IsMaximized() || a.win.IsFullScreen()
		trackSquare(a.win, &a.square)
		a.win.SetVibrancy(mygo.VibrancySidebar)
		a.focused.Store(a.win.IsFocused())
		a.win.OnFocus(func() {
			a.focused.Store(true)
			a.refreshStatuses()
			a.win.Invalidate()
		})
		a.win.OnBlur(func() { a.focused.Store(false) })
		a.refreshStatuses()
		go a.pollPads()
	})
	mygo.App.OnSecondInstance(func([]string, string) {
		if a.win != nil {
			a.win.Show()
			a.win.Focus()
		}
	})
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
