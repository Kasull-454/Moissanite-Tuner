package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/game/gamepad"
)

// A pad drives the window as the keyboard would: up and down move the
// pad's cursor, South chooses, East goes back, the shoulders switch the
// category, West searches and North switches starting at login.

type cmd int

const (
	cmdUp cmd = iota
	cmdDown
	cmdAccept
	cmdBack
	cmdPrevTab
	cmdNextTab
	cmdSearch
	cmdStartup
)

// snap is what a pad reads at one time, as the commands need it.
type snap struct {
	up, down                 bool
	south, east, west, north bool
	lb, rb                   bool
	y                        float32 // the left stick, down positive
}

func snapOf(s gamepad.State) snap {
	_, y := s.LeftStick()
	return snap{
		up: s.Pressed(gamepad.Up), down: s.Pressed(gamepad.Down),
		south: s.Pressed(gamepad.South), east: s.Pressed(gamepad.East),
		west: s.Pressed(gamepad.West), north: s.Pressed(gamepad.North),
		lb: s.Pressed(gamepad.LeftShoulder), rb: s.Pressed(gamepad.RightShoulder),
		y: y,
	}
}

func (s snap) idle() bool {
	return s == snap{y: s.y} && s.dir() == 0
}

// stickTilt is how far the stick must lean to move the cursor.
const stickTilt = 0.5

// dir is where the pad points: -1 up, 1 down, 0 neither.
func (s snap) dir() int {
	switch {
	case s.up:
		return -1
	case s.down:
		return 1
	case s.y <= -stickTilt:
		return -1
	case s.y >= stickTilt:
		return 1
	}
	return 0
}

// Held up or down, the cursor moves once, then again after a pause, then
// steadily, as a key held does.
const (
	repeatDelay = 380 * time.Millisecond
	repeatEvery = 110 * time.Millisecond
)

// padInput turns one pad's states into commands.
type padInput struct {
	// armed is false until every control has been let go once: the
	// button that opened a dialog, or that was held as the window came to
	// the front, does nothing.
	armed    bool
	last     snap
	dir      int
	repeatAt time.Time
}

func (p *padInput) reset() { *p = padInput{} }

func (p *padInput) update(s snap, now time.Time) []cmd {
	if !p.armed {
		p.armed = s.idle()
		p.last = s
		return nil
	}
	var out []cmd
	d := s.dir()
	switch {
	case d != p.dir && d != 0:
		out = append(out, dirCmd(d))
		p.repeatAt = now.Add(repeatDelay)
	case d != 0 && !now.Before(p.repeatAt):
		out = append(out, dirCmd(d))
		p.repeatAt = now.Add(repeatEvery)
	}
	p.dir = d
	press := func(on, was bool, c cmd) {
		if on && !was {
			out = append(out, c)
		}
	}
	press(s.south, p.last.south, cmdAccept)
	press(s.east, p.last.east, cmdBack)
	press(s.west, p.last.west, cmdSearch)
	press(s.north, p.last.north, cmdStartup)
	press(s.lb, p.last.lb, cmdPrevTab)
	press(s.rb, p.last.rb, cmdNextTab)
	p.last = s
	return out
}

func dirCmd(d int) cmd {
	if d < 0 {
		return cmdUp
	}
	return cmdDown
}

// changesContext tells the commands after which the rest of a reading is
// dropped and the pad must be let go: they open or close a dialog, launch a
// terminal, or move the focus.
func (c cmd) changesContext() bool {
	return c == cmdAccept || c == cmdBack || c == cmdSearch || c == cmdStartup
}

// padFamily is how a pad names its face buttons.
type padFamily int

const (
	familyXbox padFamily = iota
	familyPlayStation
	familyNintendo
)

func familyOf(name string) padFamily {
	n := strings.ToLower(name)
	switch {
	case strings.Contains(n, "playstation"), strings.Contains(n, "dualsense"), strings.Contains(n, "dualshock"),
		strings.Contains(n, "sony"), n == "wireless controller":
		return familyPlayStation
	case strings.Contains(n, "nintendo"), strings.Contains(n, "pro controller"), strings.Contains(n, "joy-con"):
		return familyNintendo
	}
	return familyXbox
}

// glyph is the face button's symbol for a command, on the pad's family:
// South, East, West and North.
func (f padFamily) glyph(c cmd) string {
	var g [4]string
	switch f {
	case familyPlayStation:
		g = [4]string{"✕", "○", "□", "△"}
	case familyNintendo:
		g = [4]string{"B", "A", "Y", "X"}
	default:
		g = [4]string{"A", "B", "X", "Y"}
	}
	switch c {
	case cmdAccept:
		return g[0]
	case cmdBack:
		return g[1]
	case cmdSearch:
		return g[2]
	case cmdStartup:
		return g[3]
	case cmdPrevTab:
		if f == familyPlayStation {
			return "L1"
		}
		if f == familyNintendo {
			return "L"
		}
		return "LB"
	case cmdNextTab:
		if f == familyPlayStation {
			return "R1"
		}
		if f == familyNintendo {
			return "R"
		}
		return "RB"
	}
	return ""
}

// pollPads reads the pads while the window is in front, about sixty times
// a second, and hands their commands to dispatch on the main thread.
// Behind other windows it reads nothing: evdev would still report the
// buttons pressed for another app.
func (a *App) pollPads() {
	inputs := map[*gamepad.Pad]*padInput{}
	tick := time.NewTicker(16 * time.Millisecond)
	defer tick.Stop()
	for now := range tick.C {
		if !a.focused.Load() {
			clear(inputs)
			continue
		}
		pads := gamepad.Pads()
		for p := range inputs {
			if !p.Connected() {
				delete(inputs, p)
			}
		}
		for _, p := range pads {
			in := inputs[p]
			if in == nil {
				in = &padInput{}
				inputs[p] = in
			}
			cmds := in.update(snapOf(p.State()), now)
			for _, c := range cmds {
				fam := familyOf(p.Name())
				a.update(func() { a.padCommand(c, fam) })
				if c.changesContext() {
					// Every pad starts over, released, in what the command opened.
					for _, other := range inputs {
						other.reset()
					}
					break
				}
			}
		}
	}
}
