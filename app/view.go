package main

// The window is kiriGO's (libchiyuki/kirigo): a Kirigami-like application
// window with the categories in its global drawer, then Impostazioni and
// Informazioni, and one page at a time, in Plasma's colors and style.

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

const dlgW = 440

// Sections the drawer shows besides the categories.
const (
	secScreen   = ""
	secSettings = "settings"
	secAbout    = "about"
)

// screenIcons are the drawer's icons for the categories, in turn, where
// the configuration names none.
var screenIcons = []string{
	"preferences-system", "applications-games", "preferences-desktop-theme",
	"preferences-desktop-peripherals", "system-software-update", "tools-report-bug",
	"applications-utilities", "preferences-other",
}

// setupKirigo fills the kiriGO app's drawer and page with what the app
// shows now; the view calls it before every frame.
func (a *App) setupKirigo() {
	k := &a.k
	searching := strings.TrimSpace(a.query) != ""
	k.Drawer = k.Drawer[:0]
	for i, s := range a.cfg.Screens {
		icon := s.Icon
		if icon == "" {
			icon = screenIcons[i%len(screenIcons)]
		}
		k.Drawer = append(k.Drawer, kirigo.Action{
			Text: s.Title, Icon: icon,
			Checked: a.section == secScreen && i == a.tab && !searching,
			Do:      func() { a.section, a.query = secScreen, ""; a.selectTab(i); a.setupKirigo() },
		})
	}
	k.Drawer = append(k.Drawer,
		kirigo.Action{Text: "Impostazioni", Icon: "configure", Checked: a.section == secSettings,
			Do: func() { a.section = secSettings; a.setupKirigo() }},
		kirigo.Action{Text: "Informazioni", Icon: "help-about", Checked: a.section == secAbout,
			Do: func() { a.section = secAbout; a.setupKirigo() }},
	)

	var pg *kirigo.Page
	switch a.section {
	case secSettings:
		pg = &a.settingsPg
		pg.Title, pg.Key, pg.Content = "Impostazioni", "settings", a.settingsPage
	case secAbout:
		pg = &a.aboutPg
		pg.Title, pg.Key, pg.Content = "Informazioni", "about", a.aboutPage
	default:
		pg = &a.mainPg
		pg.Content = a.mainPage
		pg.Actions = []kirigo.Action{{Text: "Ricontrolla gli stati", Icon: "view-refresh", Do: a.refreshStatuses}}
		switch {
		case searching:
			pg.Title, pg.Key = "Risultati per “"+strings.TrimSpace(a.query)+"”", "search"
		case a.tab < len(a.cfg.Screens):
			pg.Title, pg.Key = a.cfg.Screens[a.tab].Title, "screen-"+strconv.Itoa(a.tab)
		default:
			pg.Title, pg.Key = "Moissanite Tuner", "empty"
		}
	}
	if k.Pages.Top() != pg || k.Pages.Depth() != 1 {
		k.Pages.ReplaceAll(pg)
	}
}

// frame runs before every frame, as kiriGO's App.Frame: the cursor follows
// the search, the drawer and the page follow what the app shows, and a
// toast shows.
func (a *App) frame(c *ui.Context) {
	a.syncQuery()
	a.setupKirigo()
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
}

// overlay is what goes over the whole window, kiriGO's App.Overlay: the
// dialog of the action open.
func (a *App) overlay(c *ui.Context) {
	pc := &kirigo.PageContext{App: &a.k, Palette: a.k.Palette(), Style: a.k.CurrentStyle()}
	a.dialog(c, pc)
}

// view is the window's view, kiriGO's; tests draw it.
func (a *App) view(c *ui.Context) { a.k.View(c) }

// mainPage is a category's actions, or the search's results, with the
// dialog of the action open.
func (a *App) mainPage(c *ui.Context, pc *kirigo.PageContext) {
	p := pc.Palette
	if a.err != "" {
		kirigo.PlaceholderMessage(c, pc, "dialog-error", "Non riesco a leggere la configurazione", a.err)
		return
	}
	ph := "Cerca in tutte le categorie"
	if a.pad {
		ph = a.family.glyph(cmdSearch) + "  " + ph
	}
	ui.SearchField(c, &a.query).Ref(&a.search).Placeholder(ph).FillWidth()
	if a.pad {
		a.padLegend(c, pc, true)
	}
	if d := a.screenDescription(); d != "" {
		ui.Text(c, d).TextColor(p.MutedText)
	}
	list := a.shown()
	a.cursor = min(a.cursor, max(len(list)-1, 0))
	if len(list) == 0 {
		kirigo.PlaceholderMessage(c, pc, "edit-find", "Nessuna azione", "Nessuna voce corrisponde alla ricerca.")
	}
	for i, act := range list {
		a.actionCard(c, pc, i, act)
	}
	a.reveal = false
}

func (a *App) screenDescription() string {
	if strings.TrimSpace(a.query) == "" && a.tab < len(a.cfg.Screens) {
		return a.cfg.Screens[a.tab].Description
	}
	return ""
}

func (a *App) actionCard(c *ui.Context, pc *kirigo.PageContext, i int, act *action) {
	p := pc.Palette
	key := act.ID
	if key == "" {
		key = act.Title
	}
	cur := a.pad && i == a.cursor
	card := kirigo.Card(c.Key("act-"+key), pc, func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, act.Title).Bold().TextColor(p.ViewText)
				if act.Description != "" {
					ui.Text(c, act.Description).FontSize(12.5).TextColor(p.MutedText).Wrap()
				}
			})
			if act.StatusScript != "" && act.ID != "" {
				st, ok := a.statuses[act.ID]
				statusChip(c, pc, st, !ok)
			}
			if cur {
				padChip(c, pc, a.family.glyph(cmdAccept))
			} else if !act.managed() {
				if svg := kirigo.Icon("utilities-terminal", 16); svg != nil {
					ui.Icon(c, svg).Size(16, 16).TextColor(p.MutedText).Shrink(0)
				}
			}
		})
	}).Label(act.Title).Cursor(ui.CursorPointer)
	switch {
	case cur:
		card.Border(2, p.Accent)
		if a.reveal {
			card.ScrollIntoView()
		}
	case card.Hovered():
		card.Border(1, p.Accent.Alpha(0.6))
	}
	if card.Clicked() {
		a.cursor = i
		a.activate(act)
	}
}

// statusChip is an action's status, as its status script tells it.
func statusChip(c *ui.Context, pc *kirigo.PageContext, st string, checking bool) {
	p := pc.Palette
	text, col := st, p.MutedText
	switch {
	case checking:
		text = "controllo…"
	case st == "":
		text = "sconosciuto"
	case st == "timeout":
		text, col = "tempo scaduto", p.Neutral
	}
	ui.Text(c, text).FontSize(11.5).FontWeight(500).TextColor(col).Padding(3, 8).Radius(pc.Style.FrameRadius).
		Background(p.Tint).SingleLine().Shrink(0)
}

// padChip is a pad button's symbol, as a key cap.
func padChip(c *ui.Context, pc *kirigo.PageContext, glyph string) ui.Element {
	p := pc.Palette
	return ui.Text(c, glyph).FontSize(11).FontWeight(700).TextColor(p.ViewText).Padding(1, 6).MinWidth(20).TextAlign(ui.Center).
		Radius(pc.Style.ButtonRadius).Background(p.Tint).Border(1, p.Separator).SingleLine().Shrink(0)
}

func legend(c *ui.Context, pc *kirigo.PageContext, glyph, what string) {
	padChip(c, pc, glyph)
	ui.Text(c, what).FontSize(12).TextColor(pc.Palette.MutedText).Margin(0, 10, 0, 2)
}

// padLegend is what the pad's buttons do, while a pad drives the window.
func (a *App) padLegend(c *ui.Context, pc *kirigo.PageContext, page bool) {
	f := a.family
	ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
		legend(c, pc, "↑↓", "Muovi")
		legend(c, pc, f.glyph(cmdAccept), "Scegli")
		if !page {
			legend(c, pc, f.glyph(cmdBack), "Chiudi")
			return
		}
		legend(c, pc, f.glyph(cmdBack), "Indietro")
		legend(c, pc, f.glyph(cmdPrevTab)+"/"+f.glyph(cmdNextTab), "Categorie")
		legend(c, pc, f.glyph(cmdStartup), "Avvio all'accesso")
	})
}

// dialog is a managed action's options, the one its status matches marked.
func (a *App) dialog(c *ui.Context, pc *kirigo.PageContext) {
	if a.dlg == nil {
		return
	}
	p, st := pc.Palette, pc.Style
	act := a.dlg
	ui.DialogBase(c, &a.dlgOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.35))
		panel.Width(dlgW).Padding(20).Gap(12).Radius(st.FrameRadius+4).Background(p.View).
			Border(1, p.Separator).Shadow(0, 12, 32, 0, ui.RGBA(0, 0, 0, 0.3))
		kirigo.Heading(c, pc, act.Title, 3)
		if act.Description != "" {
			ui.Text(c, act.Description).FontSize(12.5).TextColor(p.MutedText).Wrap()
		}
		if act.StatusScript != "" {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "Stato").FontSize(12).TextColor(p.MutedText)
				if a.checking {
					ui.Spinner(c).Size(12, 12)
				}
				statusChip(c, pc, a.status, a.checking)
			})
		}
		ui.Column(c).Gap(6).Margin(4, 0, 0, 0).Children(func() {
			for i, o := range act.Options {
				a.optionButton(c, pc, i, o.Label, o.ID != "" && o.ID == a.status && !a.checking, func() { a.choose(o) })
			}
			a.optionButton(c, pc, len(act.Options), "Chiudi", false, a.closeDialog)
		})
		if a.pad {
			a.padLegend(c, pc, false)
		}
	})
}

// optionButton is one of the dialog's buttons: the accent's for the
// option the status matches, ringed where the pad's cursor is.
func (a *App) optionButton(c *ui.Context, pc *kirigo.PageContext, i int, label string, current bool, fn func()) {
	p, st := pc.Palette, pc.Style
	b := ui.ButtonBase(c.Key("opt-"+strconv.Itoa(i))).Height(36).Padding(0, 14).Gap(8).Radius(st.ButtonRadius).
		AlignItems(ui.Center).Label(label).Cursor(ui.CursorPointer)
	bg, fg := p.Button, p.ButtonText
	if current {
		bg, fg = p.Accent, p.AccentText
	}
	if b.Hovered() {
		bg = bg.Mix(p.Hover, 0.25)
	}
	b.Background(bg).TextColor(fg).Border(1, p.Text.Alpha(st.Frame))
	if a.pad && i == a.optCur {
		b.Border(2, p.Accent.Mix(p.Text, 0.3))
	}
	b.Children(func() {
		ui.Text(c, label).FontWeight(500).SingleLine().Grow(1)
		if current {
			ui.Text(c, "attuale").FontSize(11).TextColor(fg.Alpha(0.7))
		}
		if a.pad && i == a.optCur {
			padChip(c, pc, a.family.glyph(cmdAccept))
		}
	})
	if b.Clicked() {
		a.optCur = i
		fn()
	}
}
