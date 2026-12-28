package main

// The sidebar's header, as StratoTanker's: the distribution's logo, which
// collapses the sidebar to its icons and expands it again, its name, and a
// spinner while the statuses are being checked.

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// distro is the running system, as os-release names it.
type distro struct{ name, logo string }

// osRelease reads /etc/os-release (else /usr/lib/os-release): the
// distribution's NAME, and its LOGO, an icon of the theme.
var osRelease = sync.OnceValue(func() distro {
	var d distro
	for _, p := range []string{"/etc/os-release", "/usr/lib/os-release"} {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			k, v, ok := strings.Cut(sc.Text(), "=")
			if !ok {
				continue
			}
			v = strings.Trim(v, `"'`)
			switch k {
			case "NAME":
				d.name = v
			case "LOGO":
				d.logo = v
			}
		}
		f.Close()
		break
	}
	return d
})

// sidebarHeader is the distribution, after its logo (kiriGO's, which
// collapses and expands the sidebar).
func (a *App) sidebarHeader(c *ui.Context, collapsed bool) {
	p := a.k.Palette()
	d := osRelease()
	if collapsed {
		return
	}
	name := d.name
	if name == "" {
		name = "Moissanite Tuner"
	}
	ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			ui.Text(c, name).FontSize(14).Bold().TextColor(p.HeaderText).Ellipsis("…").Shrink(1)
			ui.Text(c, "Moissanite Tuner").FontSize(11).TextColor(p.MutedText).Ellipsis("…").Shrink(1)
		})
		if a.checkingStatuses() {
			ui.Spinner(c).Size(14, 14).Tooltip("Controllo degli stati…")
		}
	})
}

// checkingStatuses tells whether a managed action's status is still being
// checked.
func (a *App) checkingStatuses() bool {
	for _, s := range a.cfg.Screens {
		for _, act := range s.Actions {
			if act.ID != "" && act.StatusScript != "" {
				if _, ok := a.statuses[act.ID]; !ok {
					return true
				}
			}
		}
	}
	return false
}

// state is what the app keeps between runs: whether the sidebar is
// collapsed. The window buttons' size is chiyukiappsrc's.
type state struct {
	SidebarCollapsed bool `json:"sidebarCollapsed,omitempty"`
}

func stateFile() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(d, "moissanite-tuner", "state.json")
}

func (a *App) load() {
	if data, err := os.ReadFile(stateFile()); err == nil {
		_ = json.Unmarshal(data, &a.st)
	}
}

func (a *App) save() {
	if a.post != nil { // tests keep the user's file as it is
		return
	}
	_ = os.MkdirAll(filepath.Dir(stateFile()), 0o755)
	data, _ := json.MarshalIndent(a.st, "", " ")
	_ = os.WriteFile(stateFile(), data, 0o644)
}
