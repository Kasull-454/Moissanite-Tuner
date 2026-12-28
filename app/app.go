package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// App is Moissanite Tuner.
type App struct {
	// k is the window, kiriGO's; its pages are the app's.
	k                           kirigo.App
	mainPg, settingsPg, aboutPg kirigo.Page
	// section is what the drawer shows: a category (secScreen), the
	// settings or the about page.
	section string
	focused atomic.Bool
	st      state

	cfgPath string
	cfg     *config
	err     string // why the configuration could not be read

	tab       int
	query     string
	lastQuery string // the query the cursor was placed for
	search    ui.Ref
	// cursor is the pad's place in the list shown: the category's actions,
	// or the search's results.
	cursor int
	// reveal asks the view to scroll the pad's action into view, once.
	reveal bool

	// pad tells that the pad drives the window: the view shows its cursor
	// and its buttons, of the family named.
	pad    bool
	family padFamily

	// The open dialog, its options' cursor and the status it found.
	dlg      *action
	dlgOpen  bool
	optCur   int
	checking bool
	status   string
	statusID int // the latest check, so an older one's answer is dropped

	// statuses are the managed actions' statuses, by id, shown in the list.
	statuses map[string]string

	startup bool
	toast   string

	// post, in tests, takes what update runs on the main thread
	post func(func())
	// run starts a script in a terminal; tests replace it.
	run func(script string) error
	// writeScale sets the window buttons' size in chiyukiappsrc; tests
	// replace it.
	writeScale func(scale string) error
}

func newApp(cfgPath string) *App {
	a := &App{statuses: map[string]string{}, run: runInTerminal, writeScale: writeScalePref, cfgPath: cfgPath}
	a.load()
	a.k.Title = "Moissanite Tuner"
	a.k.AppID = appID
	// The sidebar collapses to its icons from the distribution's logo, in
	// its header, as StratoTanker's.
	a.k.Sidebar = kirigo.Sidebar{
		Collapsible: true, Collapsed: a.st.SidebarCollapsed,
		LogoIcons: []string{osRelease().logo, "distributor-logo", "start-here-kde"}, LogoSize: 28,
		Logo: kirigo.Icon("preferences-system", 22), Header: a.sidebarHeader,
		OnToggle: func(collapsed bool) {
			a.st.SidebarCollapsed = collapsed
			a.save()
			a.invalidate()
		},
	}
	// Before every frame the drawer and the page follow what the app shows;
	// after it, the dialog of the action open.
	a.k.Frame = a.frame
	a.k.Overlay = a.overlay
	cfg, err := loadConfig(cfgPath)
	if err != nil {
		a.err = err.Error()
		cfg = &config{}
	}
	a.cfg = cfg
	return a
}

func (a *App) invalidate() {
	if a.k.Window != nil {
		a.k.Window.Invalidate()
	}
}

func (a *App) update(fn func()) {
	switch {
	case a.post != nil:
		a.post(fn)
	case a.k.Window != nil:
		a.k.Window.Update(fn)
	}
}

// shown is the list the pad moves in: the search's results while there is
// a search, else the category's actions.
func (a *App) shown() []*action {
	if strings.TrimSpace(a.query) != "" {
		var out []*action
		for _, s := range a.cfg.Screens {
			for _, act := range s.Actions {
				if act.matches(a.query) {
					out = append(out, act)
				}
			}
		}
		return out
	}
	if a.tab < len(a.cfg.Screens) {
		return a.cfg.Screens[a.tab].Actions
	}
	return nil
}

// padCommand runs a pad's command, on the main thread.
func (a *App) padCommand(c cmd, fam padFamily) {
	a.pad, a.family = true, fam
	a.dispatch(c)
	a.setupKirigo()
}

// syncQuery puts the cursor back on the first result as the search changes.
func (a *App) syncQuery() {
	if a.query != a.lastQuery {
		a.lastQuery = a.query
		a.cursor, a.reveal = 0, true
	}
}

func (a *App) dispatch(c cmd) {
	a.syncQuery()
	if a.dlgOpen {
		a.dialogCommand(c)
		return
	}
	if a.section != secScreen {
		// In the settings and the about page the pad goes back to the
		// categories: B, or a shoulder to the category it was on.
		switch c {
		case cmdBack, cmdPrevTab, cmdNextTab:
			a.section = secScreen
			a.reveal = true
		case cmdStartup:
			a.setStartup(!a.startup)
		}
		return
	}
	list := a.shown()
	searching := strings.TrimSpace(a.query) != ""
	switch c {
	case cmdUp, cmdDown:
		if len(list) == 0 {
			return
		}
		step := 1
		if c == cmdUp {
			step = -1
		}
		a.cursor = min(max(a.cursor+step, 0), len(list)-1)
		a.reveal = true
	case cmdPrevTab, cmdNextTab:
		if searching || len(a.cfg.Screens) == 0 {
			return
		}
		n := len(a.cfg.Screens)
		step := 1
		if c == cmdPrevTab {
			step = -1
		}
		a.selectTab((a.tab + step + n) % n)
	case cmdAccept:
		if a.cursor < len(list) {
			a.activate(list[a.cursor])
		}
	case cmdBack:
		if searching {
			a.query = ""
			a.cursor, a.reveal = 0, true
		}
	case cmdSearch:
		a.search.Focus()
		openSteamKeyboard()
	case cmdStartup:
		a.setStartup(!a.startup)
		if a.startup {
			a.toast = "Avvio all'accesso attivo"
		} else {
			a.toast = "Avvio all'accesso spento"
		}
	}
}

func (a *App) selectTab(i int) {
	a.tab = i
	a.cursor, a.reveal = 0, true
}

// dialogCommand moves among the dialog's options, and the close button
// after them.
func (a *App) dialogCommand(c cmd) {
	n := len(a.dlg.Options) + 1 // the options, then Chiudi
	switch c {
	case cmdUp:
		a.optCur = max(a.optCur-1, 0)
	case cmdDown:
		a.optCur = min(a.optCur+1, n-1)
	case cmdAccept:
		if a.optCur < len(a.dlg.Options) {
			a.choose(a.dlg.Options[a.optCur])
		} else {
			a.closeDialog()
		}
	case cmdBack:
		a.closeDialog()
	}
}

// activate runs an action: a managed one opens its dialog, else its
// script runs in a terminal.
func (a *App) activate(act *action) {
	if !act.managed() {
		a.launch(act.Script)
		return
	}
	a.dlg, a.dlgOpen, a.optCur = act, true, 0
	a.checkDialog()
}

func (a *App) closeDialog() {
	a.dlgOpen = false
	a.statusID++
}

// checkDialog runs the dialog's status script, in the background, then
// puts the pad's cursor on the option it matches.
func (a *App) checkDialog() {
	act := a.dlg
	a.status = ""
	if act.StatusScript == "" {
		a.checking = false
		return
	}
	a.checking = true
	a.statusID++
	id := a.statusID
	go func() {
		st := runStatus(act.StatusScript)
		a.update(func() {
			if id != a.statusID {
				return
			}
			a.checking, a.status = false, st
			if act.ID != "" {
				a.statuses[act.ID] = st
			}
			for i, o := range act.Options {
				if o.ID == st {
					a.optCur = i
				}
			}
		})
	}()
}

func (a *App) choose(o option) {
	a.launch(o.Script)
	a.closeDialog()
}

func (a *App) launch(script string) {
	if strings.TrimSpace(script) == "" {
		return
	}
	if err := a.run(script); err != nil {
		a.toast = "Non riesco ad aprire il terminale: " + err.Error()
	}
}

// refreshStatuses checks every managed action's status, in the
// background: at start, and as the window comes back to the front, when a
// script run in a terminal may have changed it.
func (a *App) refreshStatuses() {
	for _, s := range a.cfg.Screens {
		for _, act := range s.Actions {
			if act.ID == "" || act.StatusScript == "" {
				continue
			}
			go func() {
				st := runStatus(act.StatusScript)
				a.update(func() { a.statuses[act.ID] = st })
			}()
		}
	}
	if a.dlgOpen {
		a.checkDialog()
	}
}

func (a *App) setStartup(on bool) {
	if a.post == nil {
		if err := mygo.App.SetOpenAtLogin(on); err != nil {
			a.toast = "Avvio all'accesso: " + err.Error()
			return
		}
	}
	a.startup = on
}

// statusTimeout bounds a status script, which runs without a terminal.
const statusTimeout = 3 * time.Second

// runStatus runs a status script and returns the first line it prints:
// "" when it fails, "timeout" when it takes too long.
func runStatus(script string) string {
	ctx, cancel := context.WithTimeout(context.Background(), statusTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "bash", "--noprofile", "--norc", "-c", script).Output()
	if ctx.Err() != nil {
		return "timeout"
	}
	if err != nil && len(out) == 0 {
		return ""
	}
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return strings.TrimSpace(line)
}

// runInTerminal runs a script in the desktop's terminal.
func runInTerminal(script string) error {
	args := []string{"bash", "--noprofile", "--norc", "-lc", script}
	if _, err := exec.LookPath("xdg-terminal-exec"); err == nil {
		return exec.Command("xdg-terminal-exec", append([]string{"--app-id=dev.moissanite.tuner", "--title=Moissanite Tuner", "--"}, args...)...).Start()
	}
	return exec.Command("konsole", append([]string{"-e"}, args...)...).Start()
}

// openSteamKeyboard asks Steam for its keyboard, in Gaming Mode, where
// there is no other.
func openSteamKeyboard() {
	if os.Getenv("GAMESCOPE_WAYLAND_DISPLAY") == "" && !strings.Contains(strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")), "gamescope") {
		return
	}
	_ = exec.Command("steam", "-ifrunning", "steam://open/keyboard").Start()
}
