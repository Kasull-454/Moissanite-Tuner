package main

// The look, the surfaces and the windows are libchiyuki's, shared with
// SiC-tty and Beauty BlackBird: packages look and frame.

import (
	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/frame"
	"github.com/Kasull-454/libchiyuki/look"
)

type palette = look.Palette

// windowStyle is the frame of Moissanite Tuner's windows.
var windowStyle = frame.Style{Class: "moissanitetuner", Radius: cardRadius, BarMid: barMid}

var (
	lookFor    = look.For
	paletteFor = look.PaletteFor
	themed     = look.Theme

	raised   = look.Raised
	paned    = look.Paned
	chosen   = look.Chosen
	floating = look.Floating
	face     = look.Face

	fieldFace       = look.FieldFace
	focusEdge       = look.FocusEdge
	button          = look.Button
	defaultButton   = look.DefaultButton
	dangerButton    = look.DangerButton
	toggle          = look.Toggle
	iconButton      = look.IconButton
	plainIconButton = look.PlainIconButton
	quietIconButton = look.QuietIconButton

	ownControls   = frame.OwnControls
	roundsWindows = frame.Rounds
	trackSquare   = frame.TrackSquare
)

// newWindow makes a window of the app: a rounded card, with its buttons.
func newWindow(o mygo.WindowOptions) *mygo.Window { return frame.New(o, windowStyle) }

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
