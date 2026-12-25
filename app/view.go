package main

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	navW   = 220
	footH  = 40
	dlgW   = 420
	cardPd = 12
)

func (a *App) view(c *ui.Context) {
	pal := paletteFor(c)
	c.SetTheme(themed(c, pal))
	a.syncQuery()
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	win := windowBody(c, pal, !a.square)
	win.Children(func() {
		a.header(c, pal)
		ui.Row(c).Grow(1).MinHeight(0).Children(func() {
			if a.err != "" {
				ui.Column(c).Grow(1).Center().Gap(8).Padding(24).Children(func() {
					ui.Icon(c, warningIcon).Size(20, 20).TextColor(pal.Attention)
					ui.Text(c, "Non riesco a leggere la configurazione").FontSize(14).FontWeight(600).TextColor(pal.Text)
					ui.Text(c, a.err).FontSize(12).TextColor(pal.TextMuted).Wrap()
				})
				return
			}
			a.nav(c, pal)
			a.actions(c, pal)
		})
		a.footer(c, pal)
	})
	a.dialog(c, pal)
	a.reveal = false
}

// windowBody fills the window with the card's color, rounded as SiC-tty's
// where the view draws the window's shape.
func windowBody(c *ui.Context, pal *palette, rounded bool) ui.Element {
	win := ui.Column(c).Fill().Background(pal.Card)
	if roundsWindows() && rounded {
		c.Root().Background(ui.Transparent)
		win.Radius(cardRadius).Clip()
	} else {
		c.Root().Background(pal.Card)
	}
	return win
}

func (a *App) header(c *ui.Context, pal *palette) {
	bar := a.bar(pal, a.win)
	ui.Row(c).Height(headerH).Shrink(0).AlignItems(ui.Center).Padding(0, bar.RightPad(10), 0, bar.LeftPad(headerLead)).Gap(10).DragWindow().Children(func() {
		bar.Left(c)
		ui.Icon(c, gemIcon).Size(18, 18).TextColor(pal.Accent).Shrink(0)
		ui.Text(c, "Moissanite Tuner").FontSize(14).FontWeight(650).TextColor(pal.Text).SingleLine().Shrink(0)
		ui.Text(c, "Regolazioni e script del sistema").FontSize(12).TextColor(pal.TextMuted).SingleLine().Shrink(1).MinWidth(0).Ellipsis("…")
		ui.Spacer(c)
		ph := "Cerca"
		if a.pad {
			ph = a.family.glyph(cmdSearch) + "  Cerca"
		}
		ui.SearchField(c, &a.query).Ref(&a.search).Placeholder(ph).Width(240).Shrink(1).MinWidth(120)
		if quietIconButton(c, "settings", settingsIcon, "Impostazioni", pal).Tooltip("Impostazioni").Clicked() {
			a.openSettings()
		}
		bar.Right(c)
	})
}

// nav is the categories, the screens of the configuration.
func (a *App) nav(c *ui.Context, pal *palette) {
	searching := strings.TrimSpace(a.query) != ""
	ui.Scroll(c.Key("nav")).Width(navW).Shrink(0).AlignSelf(ui.Stretch).Padding(4, 10, 12, 14).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Margin(4, 0, 6, 4).Children(func() {
			ui.Text(c, "Categorie").FontSize(12).FontWeight(600).TextColor(pal.TextMuted)
			ui.Spacer(c)
			if a.pad && !searching {
				padChip(c, pal, a.family.glyph(cmdPrevTab))
				padChip(c, pal, a.family.glyph(cmdNextTab)).Margin(0, 0, 0, 4)
			}
		})
		for i, s := range a.cfg.Screens {
			sel := i == a.tab && !searching
			row := ui.ButtonBase(c.Key("tab-"+strconv.Itoa(i))).Row().AlignItems(ui.Center).Padding(8, 10).Radius(10).
				Label(s.Title).Cursor(ui.CursorPointer)
			switch {
			case sel:
				chosen(row.Background(pal.RowSelected), pal)
			case row.Hovered():
				row.Background(pal.RowHover)
			}
			row.Children(func() {
				col := pal.Text
				if !sel {
					col = pal.TextMuted
				}
				ui.Text(c, s.Title).FontSize(13).FontWeight(500).TextColor(col).SingleLine().Grow(1).MinWidth(0).Ellipsis("…")
				ui.Text(c, strconv.Itoa(len(s.Actions))).FontSize(11).TextColor(pal.TextFaint)
			})
			if row.Clicked() {
				a.query = ""
				a.selectTab(i)
			}
		}
	})
}

// actions is the list of the category's actions, or the search's results.
func (a *App) actions(c *ui.Context, pal *palette) {
	list := a.shown()
	a.cursor = min(a.cursor, max(len(list)-1, 0))
	paned(ui.Column(c).Grow(1).MinWidth(0).AlignSelf(ui.Stretch).Margin(0, cardGap, 0, 0).Radius(cardRadius-2).Background(pal.Popover), pal).Clip().Children(func() {
		title := ""
		if strings.TrimSpace(a.query) != "" {
			title = "Risultati per “" + strings.TrimSpace(a.query) + "”"
		} else if a.tab < len(a.cfg.Screens) {
			title = a.cfg.Screens[a.tab].Title
		}
		ui.Text(c, title).FontSize(15).FontWeight(650).TextColor(pal.Text).Margin(14, 16, 4, 16)
		if strings.TrimSpace(a.query) == "" && a.tab < len(a.cfg.Screens) && a.cfg.Screens[a.tab].Description != "" {
			ui.Text(c, a.cfg.Screens[a.tab].Description).FontSize(12).TextColor(pal.TextMuted).Margin(0, 16, 2, 16)
		}
		if len(list) == 0 {
			ui.Text(c, "Nessuna azione").FontSize(13).TextColor(pal.TextMuted).Margin(8, 16)
			return
		}
		ui.Scroll(c.Key("list-"+strconv.Itoa(a.tab)+"-"+a.query)).Grow(1).Padding(8, 12, 12, 12).Gap(8).Children(func() {
			for i, act := range list {
				a.actionCard(c, pal, i, act)
			}
		})
	})
}

func (a *App) actionCard(c *ui.Context, pal *palette, i int, act *action) {
	key := act.ID
	if key == "" {
		key = act.Title
	}
	cur := a.pad && i == a.cursor
	b := ui.ButtonBase(c.Key("act-"+key)).Row().AlignItems(ui.Center).Gap(12).Padding(cardPd, 14).Radius(10).
		Label(act.Title).Cursor(ui.CursorPointer)
	bg := pal.Card
	switch {
	case cur:
		bg = bg.Mix(pal.Accent, 0.12)
	case b.Hovered():
		bg = bg.Mix(pal.Text, 0.03)
	}
	raised(b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 90 * time.Millisecond})), pal)
	if cur {
		// A ring of the accent around the card, over its edge.
		b.Shadow(0, 0, 0, 2, pal.Accent)
		if a.reveal {
			b.ScrollIntoView()
		}
	}
	b.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, act.Title).FontSize(13.5).FontWeight(600).TextColor(pal.Text)
			if act.Description != "" {
				ui.Text(c, act.Description).FontSize(12).TextColor(pal.TextMuted).Wrap()
			}
		})
		if act.StatusScript != "" && act.ID != "" {
			st, ok := a.statuses[act.ID]
			statusChip(c, pal, st, !ok)
		}
		if cur {
			padChip(c, pal, a.family.glyph(cmdAccept))
		} else if !act.managed() {
			ui.Icon(c, terminalIcon).Size(15, 15).TextColor(pal.TextFaint).Shrink(0)
		}
	})
	if b.Clicked() {
		a.cursor = i
		a.activate(act)
	}
}

// statusChip is an action's status, as its status script tells it.
func statusChip(c *ui.Context, pal *palette, st string, checking bool) {
	text, col := st, pal.TextMuted
	switch {
	case checking:
		text = "controllo…"
	case st == "":
		text = "sconosciuto"
	case st == "timeout":
		text, col = "tempo scaduto", pal.Attention
	}
	ui.Text(c, text).FontSize(11.5).FontWeight(500).TextColor(col).Padding(3, 8).Radius(6).Background(pal.Chip).SingleLine().Shrink(0)
}

// padChip is a pad button's symbol, as a key cap.
func padChip(c *ui.Context, pal *palette, glyph string) ui.Element {
	return ui.Text(c, glyph).FontSize(11).FontWeight(700).TextColor(pal.Text).Padding(1, 6).MinWidth(20).TextAlign(ui.Center).
		Radius(6).Background(pal.Chip).Border(1, pal.Text.Alpha(0.14)).SingleLine().Shrink(0)
}

// footer is the pad's legend, while a pad drives the window, and the
// switch that starts the app at login.
func (a *App) footer(c *ui.Context, pal *palette) {
	ui.Row(c).Height(footH).Shrink(0).AlignItems(ui.Center).Padding(0, 16).Gap(6).Children(func() {
		if a.pad {
			legend(c, pal, "↑↓", "Muovi")
			legend(c, pal, a.family.glyph(cmdAccept), "Scegli")
			legend(c, pal, a.family.glyph(cmdBack), "Indietro")
			legend(c, pal, a.family.glyph(cmdPrevTab)+"/"+a.family.glyph(cmdNextTab), "Categorie")
		}
		ui.Spacer(c)
		ui.Text(c, "Avvia all'accesso").FontSize(12).TextColor(pal.TextMuted)
		on := a.startup
		toggle(c, &on, pal)
		if on != a.startup {
			a.setStartup(on)
		}
		if a.pad {
			padChip(c, pal, a.family.glyph(cmdStartup))
		}
	})
}

func legend(c *ui.Context, pal *palette, glyph, what string) {
	padChip(c, pal, glyph)
	ui.Text(c, what).FontSize(12).TextColor(pal.TextMuted).Margin(0, 10, 0, 2)
}

// dialog is a managed action's options, the one its status matches marked.
func (a *App) dialog(c *ui.Context, pal *palette) {
	if a.dlg == nil {
		return
	}
	act := a.dlg
	ui.DialogBase(c, &a.dlgOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.Overlay)
		floating(panel.Width(dlgW).Padding(20).Gap(12).Radius(cardRadius).Background(pal.Popover), pal)
		ui.Text(c, act.Title).FontSize(16).FontWeight(650).TextColor(pal.Text)
		if act.Description != "" {
			ui.Text(c, act.Description).FontSize(12.5).TextColor(pal.TextMuted).Wrap()
		}
		if act.StatusScript != "" {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "Stato").FontSize(12).TextColor(pal.TextMuted)
				if a.checking {
					ui.Spinner(c).Size(12, 12)
				}
				statusChip(c, pal, a.status, a.checking)
			})
		}
		ui.Column(c).Gap(6).Margin(4, 0, 0, 0).Children(func() {
			for i, o := range act.Options {
				a.optionButton(c, pal, i, o.Label, o.ID != "" && o.ID == a.status && !a.checking, func() { a.choose(o) })
			}
			a.optionButton(c, pal, len(act.Options), "Chiudi", false, a.closeDialog)
		})
		if a.pad {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Margin(4, 0, 0, 0).Children(func() {
				legend(c, pal, "↑↓", "Muovi")
				legend(c, pal, a.family.glyph(cmdAccept), "Scegli")
				legend(c, pal, a.family.glyph(cmdBack), "Chiudi")
			})
		}
	})
}

// optionButton is one of the dialog's buttons: the accent's for the
// option the status matches, ringed where the pad's cursor is.
func (a *App) optionButton(c *ui.Context, pal *palette, i int, label string, current bool, fn func()) {
	b := ui.ButtonBase(c.Key("opt-"+strconv.Itoa(i))).Height(36).Padding(0, 14).Gap(8).Radius(8).AlignItems(ui.Center).
		Label(label).Cursor(ui.CursorPointer)
	bg, fg := pal.Control, pal.Text
	if current {
		bg, fg = pal.Accent, ui.Hex("#ffffff")
	}
	if b.Hovered() {
		bg = bg.Mix(pal.Text, 0.05)
	}
	face(b, pal, bg).TextColor(fg)
	cur := a.pad && i == a.optCur
	if cur {
		b.Shadow(0, 0, 0, 2, pal.Accent.Mix(pal.Text, 0.35))
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(500).SingleLine().Grow(1)
		if current {
			ui.Text(c, "attuale").FontSize(11).TextColor(fg.Alpha(0.7))
		}
		if cur {
			padChip(c, pal, a.family.glyph(cmdAccept))
		}
	})
	if b.Clicked() {
		a.optCur = i
		fn()
	}
}
