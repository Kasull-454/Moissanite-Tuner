package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

var t0 = time.Unix(1000, 0)

func at(ms int) time.Time { return t0.Add(time.Duration(ms) * time.Millisecond) }

func TestPadArmsAfterRelease(t *testing.T) {
	var p padInput
	// Held as the window came to the front: nothing until let go.
	if got := p.update(snap{south: true}, at(0)); got != nil {
		t.Fatalf("held: %v", got)
	}
	if got := p.update(snap{south: true}, at(16)); got != nil {
		t.Fatalf("still held: %v", got)
	}
	p.update(snap{}, at(32))
	if got := p.update(snap{south: true}, at(48)); !slices.Equal(got, []cmd{cmdAccept}) {
		t.Fatalf("pressed: %v", got)
	}
	if got := p.update(snap{south: true}, at(64)); got != nil {
		t.Fatalf("held after press: %v", got)
	}
}

func TestPadRepeat(t *testing.T) {
	var p padInput
	p.update(snap{}, at(0))
	var n int
	for ms := 16; ms <= 1000; ms += 16 {
		n += len(p.update(snap{down: true}, at(ms)))
	}
	// One at once, then from 396 ms one every 110: 396, 506, 616, 726, 836, 946.
	if n != 7 {
		t.Fatalf("held down for a second: %d moves", n)
	}
	// The stick leans as the d-pad.
	p.reset()
	p.update(snap{}, at(0))
	if got := p.update(snap{y: -0.8}, at(16)); !slices.Equal(got, []cmd{cmdUp}) {
		t.Fatalf("stick up: %v", got)
	}
	if got := p.update(snap{y: 0.2}, at(32)); got != nil {
		t.Fatalf("stick near the middle: %v", got)
	}
}

func TestPadButtons(t *testing.T) {
	var p padInput
	p.update(snap{}, at(0))
	got := p.update(snap{east: true, west: true, north: true, lb: true, rb: true}, at(16))
	want := []cmd{cmdBack, cmdSearch, cmdStartup, cmdPrevTab, cmdNextTab}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFamily(t *testing.T) {
	for name, want := range map[string]padFamily{
		"Microsoft X-Box 360 pad": familyXbox,
		"Steam Deck":              familyXbox,
		"Sony Interactive Entertainment DualSense Wireless Controller": familyPlayStation,
		"Wireless Controller":            familyPlayStation,
		"Nintendo Switch Pro Controller": familyNintendo,
	} {
		if got := familyOf(name); got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
	if g := familyPlayStation.glyph(cmdAccept); g != "✕" {
		t.Errorf("PlayStation accept: %s", g)
	}
}

// testApp is the app on the sample configuration, its main thread drained
// by hand and its terminal recorded.
func testApp(t *testing.T) (*App, func(), *[]string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var mu sync.Mutex
	var pending []func()
	a := newApp("sample/yafti.yml")
	if a.err != "" {
		t.Fatal(a.err)
	}
	a.post = func(fn func()) { mu.Lock(); pending = append(pending, fn); mu.Unlock() }
	var ran []string
	a.run = func(s string) error { ran = append(ran, s); return nil }
	drain := func() {
		mu.Lock()
		fns := pending
		pending = nil
		mu.Unlock()
		for _, fn := range fns {
			fn()
		}
	}
	return a, drain, &ran
}

func TestNavigation(t *testing.T) {
	a, drain, ran := testApp(t)
	_ = os.Remove("/tmp/moissanite-tuner-demo")
	pad := func(cs ...cmd) {
		for _, c := range cs {
			a.padCommand(c, familyXbox)
		}
	}
	pad(cmdUp)
	if a.cursor != 0 {
		t.Fatalf("up at the top: %d", a.cursor)
	}
	pad(cmdDown, cmdDown, cmdDown, cmdDown, cmdDown)
	if a.cursor != 3 {
		t.Fatalf("down past the end: %d", a.cursor)
	}
	pad(cmdNextTab)
	if a.tab != 1 || a.cursor != 0 {
		t.Fatalf("next tab: %d %d", a.tab, a.cursor)
	}
	pad(cmdPrevTab, cmdPrevTab)
	if a.tab != 2 {
		t.Fatalf("previous tab wraps: %d", a.tab)
	}
	pad(cmdNextTab) // back to Sistema
	pad(cmdAccept)
	if len(*ran) != 1 {
		t.Fatalf("a plain action runs in a terminal: %v", *ran)
	}
	// The managed action: its dialog, the cursor on the option the status
	// matches.
	pad(cmdDown, cmdAccept)
	if !a.dlgOpen || a.dlg.ID != "demo-toggle" {
		t.Fatal("no dialog")
	}
	for deadline := time.Now().Add(5 * time.Second); a.checking && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		drain()
	}
	if a.status != "disable" || a.optCur != 1 {
		t.Fatalf("status %q, cursor %d", a.status, a.optCur)
	}
	// Tabs do nothing in the dialog; down past the options reaches Chiudi.
	pad(cmdNextTab, cmdDown, cmdDown, cmdDown)
	if a.tab != 0 || a.optCur != 2 {
		t.Fatalf("in the dialog: tab %d, cursor %d", a.tab, a.optCur)
	}
	pad(cmdUp, cmdUp, cmdAccept)
	if a.dlgOpen || (*ran)[1] != a.dlg.Options[0].Script {
		t.Fatalf("Attiva: open %v, ran %v", a.dlgOpen, *ran)
	}
	// Search: the results across categories, B clears it.
	a.query = "con il pad"
	pad(cmdDown, cmdDown)
	if n := len(a.shown()); n != 8 || a.cursor != 2 {
		t.Fatalf("results %d, cursor %d", n, a.cursor)
	}
	pad(cmdNextTab)
	if a.tab != 0 {
		t.Fatal("tabs switched while searching")
	}
	pad(cmdBack)
	if a.query != "" || a.cursor != 0 {
		t.Fatalf("back: %q %d", a.query, a.cursor)
	}
	pad(cmdStartup)
	if !a.startup {
		t.Fatal("startup")
	}
}

func TestStatusTimeout(t *testing.T) {
	if st := runStatus("sleep 5; echo enable"); st != "timeout" {
		t.Fatalf("slow: %q", st)
	}
	if st := runStatus("echo '  enable  '; echo more"); st != "enable" {
		t.Fatalf("first line: %q", st)
	}
}

// TestSnapshots draws the window headless into $SNAP_OUT, driven by the
// pad.
func TestSnapshots(t *testing.T) {
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		t.Skip("SNAP_OUT not set")
	}
	a, drain, _ := testApp(t)
	tt := ui.NewTester(a.view, 920, 640)
	settle := func() {
		for range 10 {
			time.Sleep(30 * time.Millisecond)
			drain()
		}
		tt.Advance(time.Second)
		tt.Frame()
	}
	shot := func(name string) {
		settle()
		f, _ := os.Create(filepath.Join(out, name+".png"))
		png.Encode(f, tt.Image())
		f.Close()
	}
	a.refreshStatuses()
	for _, dark := range []bool{true, false} {
		tt.SetDark(dark)
		sfx := map[bool]string{true: "-dark", false: "-light"}[dark]
		a.pad, a.tab, a.cursor, a.dlgOpen = false, 0, 0, false
		shot("mouse" + sfx)
		a.padCommand(cmdDown, familyXbox)
		shot("pad" + sfx)
		a.padCommand(cmdNextTab, familyPlayStation)
		for range 7 {
			a.padCommand(cmdDown, familyPlayStation)
			settle()
		}
		shot("pad-scrolled" + sfx)
		a.padCommand(cmdPrevTab, familyXbox)
		a.padCommand(cmdDown, familyXbox)
		a.padCommand(cmdAccept, familyXbox)
		shot("dialog" + sfx)
		a.padCommand(cmdBack, familyXbox)
	}
}

// TestSettings sets the window buttons' size in the settings window, and
// draws it into $SNAP_OUT when set.
func TestSettings(t *testing.T) {
	a, _, _ := testApp(t)
	st := ui.NewTester(a.settingsView, 860, 640)
	st.SetDark(true)
	if err := st.Click("Aspetto"); err != nil {
		t.Fatal(err)
	}
	st.Frame()
	if err := st.Click("XL"); err != nil {
		t.Fatal(err)
	}
	st.Frame()
	if a.st.WindowButtons != "xl" || a.controlScale() != 1.5 {
		t.Fatalf("window buttons %q", a.st.WindowButtons)
	}
	b := newApp("sample/yafti.yml")
	if b.st.WindowButtons != "xl" {
		t.Fatal("not saved")
	}
	if out := os.Getenv("SNAP_OUT"); out != "" {
		st.Advance(time.Second)
		st.Frame()
		f, _ := os.Create(filepath.Join(out, "settings-appearance.png"))
		png.Encode(f, st.Image())
		f.Close()
		tt := ui.NewTester(a.view, 920, 640)
		tt.SetDark(true)
		tt.Advance(time.Second)
		tt.Frame()
		f, _ = os.Create(filepath.Join(out, "main-xl.png"))
		png.Encode(f, tt.Image())
		f.Close()
	}
}

// TestBazzite reads the sample made of Bazzite Portal's entries, and draws
// some of it into $SNAP_OUT when set.
func TestBazzite(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := newApp("sample/bazzite.yml")
	if a.err != "" {
		t.Fatal(a.err)
	}
	n := 0
	for _, s := range a.cfg.Screens {
		n += len(s.Actions)
	}
	if len(a.cfg.Screens) != 6 || n != 102 {
		t.Fatalf("%d screens, %d actions", len(a.cfg.Screens), n)
	}
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		return
	}
	var mu sync.Mutex
	var pending []func()
	a.post = func(fn func()) { mu.Lock(); pending = append(pending, fn); mu.Unlock() }
	tt := ui.NewTester(a.view, 920, 640)
	tt.SetDark(true)
	shot := func(name string) {
		for range 20 {
			time.Sleep(30 * time.Millisecond)
			mu.Lock()
			fns := pending
			pending = nil
			mu.Unlock()
			for _, fn := range fns {
				fn()
			}
		}
		tt.Advance(time.Second)
		tt.Frame()
		f, _ := os.Create(filepath.Join(out, name+".png"))
		png.Encode(f, tt.Image())
		f.Close()
	}
	a.refreshStatuses()
	a.padCommand(cmdNextTab, familyXbox)
	a.padCommand(cmdDown, familyXbox)
	a.padCommand(cmdDown, familyXbox)
	shot("bazzite-install")
	for _, tab := range []int{3, 4} {
		a.selectTab(tab)
		shot("bazzite-tab" + string(rune('0'+tab)))
	}
	a.selectTab(3)
	for range 7 {
		a.padCommand(cmdDown, familyXbox)
	}
	a.padCommand(cmdAccept, familyXbox)
	shot("bazzite-dialog")
}
