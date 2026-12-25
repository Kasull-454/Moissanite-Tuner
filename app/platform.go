package main

import (
	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/controls"
)

const (
	barMid     = 30
	topBar     = 2 * barMid
	cardGap    = 8
	headerH    = 2 * (barMid - cardGap)
	cardRadius = 14
	headerLead = 14
)

// controlScale is the scale of the window controls the settings choose.
func (a *App) controlScale() float32 {
	if s, ok := controls.Scales[a.st.WindowButtons]; ok {
		return s
	}
	return 1
}

// bar is a window's buttons (keep above, minimize, maximize, close…), in
// the order and on the sides of the KDE settings: libchiyuki draws them.
func (a *App) bar(pal *palette, w *mygo.Window) *controls.Bar {
	b := &controls.Bar{
		Scale:   a.controlScale(),
		HeaderH: headerH,
		Colors: controls.Colors{
			Muted: pal.TextMuted, Text: pal.Text, Hover: pal.RowHover,
			Accent: pal.Accent, Danger: pal.Danger,
		},
		Labels: &controls.Italian,
	}
	if w != nil { // not a nil *mygo.Window in the interface
		b.Window = w
	}
	return b
}
