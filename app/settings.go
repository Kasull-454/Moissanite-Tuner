package main

// Impostazioni and Informazioni, pages of the window as in Kirigami apps.
// The window buttons' size is libchiyuki's choice, kept in chiyukiappsrc
// with the other Chiyuki apps', in the app's own group.

import (
	_ "embed"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"
)

// appID names the app's group in chiyukiappsrc: [App][moissanite-tuner].
const appID = "moissanite-tuner"

//go:embed assets/icons/icon.png
var appIcon []byte

var appIconImage = sync.OnceValue(func() ui.ImageSource {
	img, err := ui.DecodeImage(appIcon)
	if err != nil {
		return nil
	}
	return img
})

// The window buttons' sizes, by chiyukiappsrc's Scale.
var (
	scaleIDs    = []string{"s", "m", "l", "xl"}
	scaleLabels = []string{"S", "M", "L", "XL"}
)

// scale is the window buttons' size for the app, as chiyukiappsrc gives it
// ([App][moissanite-tuner], else [General]); "m" where it gives none.
func (a *App) scale() string {
	if s := kde.Current().Prefs(appID).Scale; slices.Contains(scaleIDs, s) {
		return s
	}
	return "m"
}

// writeScale sets the app's Scale in chiyukiappsrc, as kwriteconfig6 does
// for KDE's files, and has libchiyuki read it again.
func writeScalePref(s string) error {
	err := exec.Command("kwriteconfig6", "--file", kde.PrefsFile, "--group", "App", "--group", appID,
		"--key", "Scale", s).Run()
	kde.Refresh()
	return err
}

// homeShort writes a path in the home with ~.
func homeShort(p string) string {
	if h, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, h+"/") {
		return "~" + p[len(h):]
	}
	return p
}

func (a *App) settingsPage(c *ui.Context, pc *kirigo.PageContext) {
	p := pc.Palette
	kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
		f.Section("Avvio")
		f.Row("Avvia all'accesso", func() {
			on := a.startup
			if ui.Switch(c, &on).Changed() {
				a.setStartup(on)
			}
		})
		f.Section("Configurazione")
		f.Row("File in uso", func() {
			ui.Text(c, homeShort(a.cfgPath)).TextColor(p.ViewText).Grow(1).Shrink(1).Ellipsis("…")
			if ui.Button(c, "Apri").Clicked() {
				mygo.Shell.OpenPath(a.cfgPath)
			}
		})
		f.Section("Finestra")
		f.Row("Pulsanti della finestra", func() {
			i := slices.Index(scaleIDs, a.scale())
			was := i
			ui.Segmented(c.Key("window-buttons"), &i, scaleLabels...)
			if i != was {
				if err := a.writeScale(scaleIDs[i]); err != nil {
					a.toast = "Non riesco a scrivere chiyukiappsrc: " + err.Error()
				}
				a.invalidate()
			}
		})
	})
	kirigo.InlineMessage(c, pc, kirigo.Information,
		"Il config si sceglie all'avvio: moissanite-tuner /percorso/yafti.yml. "+
			"La dimensione dei pulsanti si salva in ~/.config/chiyukiappsrc, con le altre app Chiyuki.")
}

func (a *App) aboutPage(c *ui.Context, pc *kirigo.PageContext) {
	p := pc.Palette
	ui.Column(c).Gap(8).AlignItems(ui.Center).Padding(16, 0).Children(func() {
		ui.Image(c, appIconImage()).Size(72, 72).Label("Moissanite Tuner")
		kirigo.Heading(c, pc, "Moissanite Tuner", 1)
		ui.Text(c, "Regolazioni e script del sistema").TextColor(p.MutedText)
		if v := mygo.App.Version(); v != "" {
			ui.Text(c, v).FontSize(12).TextColor(p.MutedText)
		}
	})
	kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
		f.Section("Riconoscimenti")
		credit := func(name, what, link string) {
			f.Row(name, func() {
				ui.Text(c, what).TextColor(p.ViewText).Grow(1).Shrink(1)
				if link != "" {
					ui.Link(c, link, "https://"+link).FontSize(12.5)
				}
			})
		}
		credit("Kasull-454", "Ideazione e progetto", "")
		credit("libchiyuki e kiriGO", "Finestra e integrazione in KDE Plasma", "github.com/Kasull-454/libchiyuki")
		credit("MyGO", "L'interfaccia", "github.com/egoist/mygo")
		credit("yafti-gtk", "L'idea e il formato del config", "github.com/ublue-os/yafti-gtk")
	})
}
