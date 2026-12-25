package main

import (
	_ "embed"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/controls"
)

// The settings window, as SiC-tty's: its pages on the left, each in a
// card of groups of rows.

//go:embed assets/icons/icon.png
var appIcon []byte

var appIconImage = sync.OnceValue(func() ui.ImageSource {
	img, err := ui.DecodeImage(appIcon)
	if err != nil {
		return nil
	}
	return img
})

type settingsPage struct {
	id, title string
	icon      *ui.SVG
}

var settingsPages = []settingsPage{
	{id: "general", title: "Generale", icon: gearIcon},
	{id: "appearance", title: "Aspetto", icon: paintbrushIcon},
	{id: "about", title: "Informazioni", icon: infoIcon},
}

func (a *App) openSettings() {
	if a.setWin != nil {
		a.setWin.Focus()
		return
	}
	a.setWin = newWindow(mygo.WindowOptions{
		Title:     "Impostazioni di Moissanite Tuner",
		Width:     860,
		Height:    640,
		MinWidth:  700,
		MinHeight: 480,
		StateKey:  "settings",
		Content:   ui.View(a.settingsView),
	})
	a.setSquare = a.setWin.IsMaximized()
	trackSquare(a.setWin, &a.setSquare)
	a.setWin.SetVibrancy(mygo.VibrancySidebar)
	a.setWin.OnClosed(func() { a.setWin = nil })
}

func (a *App) scrollOf(id string) *ui.ScrollState {
	if a.setScroll == nil {
		a.setScroll = map[string]*ui.ScrollState{}
	}
	sc := a.setScroll[id]
	if sc == nil {
		sc = &ui.ScrollState{}
		a.setScroll[id] = sc
	}
	return sc
}

func (a *App) settingsView(c *ui.Context) {
	pal := paletteFor(c)
	c.SetTheme(themed(c, pal))
	shape := ui.Column(c).Fill()
	if roundsWindows() && !a.setSquare {
		c.Root().Background(ui.Transparent)
		shape.Radius(cardRadius).Clip().LinearGradient(lookFor(c).Base)
	} else {
		c.Root().LinearGradient(lookFor(c).Base)
	}
	shape.Children(func() {
		row := ui.Row(c).Fill().AlignItems(ui.Stretch).LinearGradient(lookFor(c).Glow)
		row.Children(func() {
			top := float32(18)
			if !ownControls {
				top = topBar
			}
			ui.Column(c).Width(212).Shrink(0).Padding(top, 10, 12, 10).Gap(2).DragWindow().Children(func() {
				ui.Text(c, "Impostazioni").FontSize(15).FontWeight(650).TextColor(pal.Text).Padding(0, 10, 10, 10)
				for _, p := range settingsPages {
					a.settingsNav(c, pal, p)
				}
				ui.Spacer(c)
			})
			ui.Column(c).Grow(1).MinWidth(0).Padding(cardGap, cardGap, cardGap, 0).Children(func() {
				card := paned(ui.Column(c).Grow(1).MinHeight(0).Radius(cardRadius).Background(pal.Card), pal).Clip()
				card.Children(func() {
					page := a.currentSettingsPage()
					bar := a.bar(pal, a.setWin)
					ui.Row(c).Height(headerH).Shrink(0).AlignItems(ui.Center).Padding(0, bar.RightPad(10), 0, bar.LeftPad(24)).DragWindow().Children(func() {
						bar.Left(c)
						ui.Text(c, page.title).FontSize(15).FontWeight(650).TextColor(pal.Text)
						ui.Spacer(c)
						bar.Right(c)
					})
					ui.Scroll(c.Key("page-"+page.id)).Grow(1).MinHeight(0).Padding(16, 24, 28, 24).
						TrackScroll(a.scrollOf(page.id)).Children(func() {
						ui.Column(c).Gap(22).MaxWidth(660).Children(func() {
							switch page.id {
							case "general":
								a.generalPage(c, pal)
							case "appearance":
								a.appearancePage(c, pal)
							case "about":
								a.aboutPage(c, pal)
							}
						})
					})
				})
			})
		})
	})
}

func (a *App) currentSettingsPage() settingsPage {
	for _, p := range settingsPages {
		if p.id == a.setPage {
			return p
		}
	}
	return settingsPages[0]
}

func (a *App) settingsNav(c *ui.Context, pal *palette, p settingsPage) {
	sel := a.currentSettingsPage().id == p.id
	item := ui.Row(c.Key("nav-"+p.id)).Height(32).Padding(0, 10).Gap(10).AlignItems(ui.Center).Radius(8).
		Cursor(ui.CursorPointer).Label(p.title)
	if pal.Dark {
		item.Border(1, ui.Transparent)
	}
	bg := ui.Transparent
	switch {
	case sel:
		bg = pal.RowSelected
		chosen(item, pal)
	case item.Hovered():
		bg = pal.RowHover
	}
	item.Background(item.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if (item.Pressed() || item.Clicked()) && !sel {
		a.setPage = p.id
	}
	item.Children(func() {
		ic := ui.Icon(c, p.icon).Size(15, 15).TextColor(pal.TextMuted)
		if sel {
			ic.TextColor(pal.Accent)
		}
		ui.Text(c, p.title).FontSize(13.5).TextColor(pal.Text).SingleLine()
	})
}

func groupTitle(c *ui.Context, pal *palette, title string) {
	ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(pal.TextMuted).Padding(0, 4)
}

// groupRows counts the rows of the group being built, so that a divider
// goes between them.
var groupRows int

func settingsGroup(c *ui.Context, pal *palette, title, note string, fn func()) {
	ui.Column(c).Gap(8).Children(func() {
		if title != "" {
			groupTitle(c, pal, title)
		}
		if fn != nil {
			groupRows = 0
			ui.Column(c).Radius(12).Background(pal.Chip).Padding(4, 16).Children(fn)
		}
		if note != "" {
			ui.Text(c, note).FontSize(12).TextColor(pal.TextFaint).LineHeight(1.4).Padding(0, 4)
		}
	})
}

func settingRow(c *ui.Context, pal *palette, label, detail string, control func()) {
	if groupRows++; groupRows > 1 {
		ui.Box(c).Height(1).Shrink(0).Background(pal.Text.Alpha(0.07))
	}
	row := ui.Row(c.Key("row-"+label)).Padding(11, 0).Gap(16).AlignItems(ui.Center)
	row.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13.5).TextColor(pal.Text)
			if detail != "" {
				ui.Text(c, detail).FontSize(12).TextColor(pal.TextMuted).LineHeight(1.35)
			}
		})
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(control)
	})
}

// segmented chooses one of ids into value: a soft track, the choice a
// lighter fill raised a hair. It reports a new choice.
func segmented(c *ui.Context, key string, value *string, ids, labels []string) bool {
	pal := paletteFor(c)
	i := max(slices.Index(ids, *value), 0)
	track, thumb := ui.RGBA(0, 0, 0, 0.06), ui.Hex("#ffffff")
	if pal.Dark {
		track, thumb = ui.RGBA(255, 255, 255, 0.07), ui.RGBA(255, 255, 255, 0.2)
	}
	seg := ui.SegmentedBase(c.Key(key), &i, len(labels))
	seg.Track.Height(24).Padding(2).Radius(7).Background(track).AlignItems(ui.Center).Children(func() {
		for n, label := range labels {
			if n > 0 {
				sep := ui.Box(c).Width(1).Height(12).Shrink(0)
				if n != i && n-1 != i {
					sep.Background(pal.Text.Alpha(0.14))
				}
			}
			s := seg.Segment(n).FillHeight().Padding(0, 12).Radius(5).Center().Cursor(ui.CursorPointer).Label(label)
			if n == i {
				s.Background(thumb)
				if pal.Dark {
					s.Shadow(0, 1, 1, 0, ui.RGBA(0, 0, 0, 0.25))
				} else {
					s.Shadow(0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.16)).Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.04))
				}
			}
			s.Children(func() {
				ui.Text(c, label).FontSize(12.5).SingleLine().TextColor(pal.Text)
			})
		}
	})
	if ids[i] != *value {
		*value = ids[i]
		return true
	}
	return false
}

// homeShort writes a path in the home with ~.
func homeShort(p string) string {
	if h, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, h+"/") {
		return "~" + p[len(h):]
	}
	return p
}

// --- Generale ---

func (a *App) generalPage(c *ui.Context, pal *palette) {
	settingsGroup(c, pal, "Avvio", "", func() {
		settingRow(c, pal, "Avvia all'accesso", "Apre Moissanite Tuner quando entri nella sessione", func() {
			on := a.startup
			toggle(c, &on, pal)
			if on != a.startup {
				a.setStartup(on)
				a.invalidate()
			}
		})
	})
	settingsGroup(c, pal, "Configurazione", "Il file delle azioni, nel formato di yafti. Si sceglie all'avvio: "+
		"moissanite-tuner /percorso/yafti.yml", func() {
		settingRow(c, pal, "File in uso", homeShort(a.cfgPath), func() {
			if button(c, "open-config", "Apri", "", false, pal) {
				mygo.Shell.OpenPath(a.cfgPath)
			}
		})
	})
}

// --- Aspetto ---

func (a *App) appearancePage(c *ui.Context, pal *palette) {
	if !ownControls {
		settingsGroup(c, pal, "Finestra", "Su questo sistema i pulsanti della finestra li disegna il sistema.", nil)
		return
	}
	settingsGroup(c, pal, "Finestra", "", func() {
		settingRow(c, pal, "Pulsanti della finestra", "S 80%, M 100%, L 125%, XL 150%", func() {
			if _, ok := controls.Scales[a.st.WindowButtons]; !ok {
				a.st.WindowButtons = "m"
			}
			if segmented(c, "window-buttons", &a.st.WindowButtons,
				[]string{"s", "m", "l", "xl"}, []string{"S", "M", "L", "XL"}) {
				a.changed()
			}
		})
	})
}

// --- Informazioni ---

func (a *App) aboutPage(c *ui.Context, pal *palette) {
	ui.Column(c).Gap(10).AlignItems(ui.Center).Padding(24, 0).Children(func() {
		ui.Image(c, appIconImage()).Size(64, 64).Label("Moissanite Tuner")
		ui.Text(c, "Moissanite Tuner").FontSize(19).FontWeight(650).TextColor(pal.Text)
		ui.Text(c, "Regolazioni e script del sistema").FontSize(13).TextColor(pal.TextMuted)
		ui.Text(c, mygo.App.Version()).FontSize(12).TextColor(pal.TextFaint)
	})
	settingsGroup(c, pal, "Riconoscimenti", "", func() {
		creditRow(c, pal, "Kasull-454", "Ideazione e progetto", "")
		creditRow(c, pal, "yafti-gtk (Universal Blue)", "L'idea e il formato del config", "github.com/ublue-os/yafti-gtk")
		creditRow(c, pal, "MyGo", "L'interfaccia", "github.com/egoist/mygo")
	})
}

func creditRow(c *ui.Context, pal *palette, name, what, link string) {
	settingRow(c, pal, name, what, func() {
		if link != "" {
			ui.Link(c, link, "https://"+link).FontSize(12.5)
		}
	})
}
