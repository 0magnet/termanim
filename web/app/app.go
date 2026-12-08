//go:build js && wasm

// Package app is the termanim command as a websh applet. With no arguments it
// opens a picker, and an animation chosen there runs until it is stopped and
// then returns to the picker.
package app

import (
	"context"
	"io"
	"sync"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"mvdan.cc/sh/v3/interp"

	"github.com/0magnet/termanim/commands"
	"github.com/0magnet/termanim/tetris"
	"github.com/0magnet/websh/shell"
	"github.com/0magnet/websh/web"
)

// Register adds the termanim command to the shell.
func Register() {
	tetris.Sound = &webSound{}
	shell.RegisterApplet("termanim", "play a terminal animation (no argument opens a picker)",
		func(_ context.Context, sh *shell.Shell, hc *interp.HandlerContext, args []string) int {
			sess := web.SessionFor(sh)
			if sess == nil {
				shell.Printf(hc.Stderr, "termanim: no terminal here\n")
				return 1
			}
			open := &opener{in: hc.Stdin, out: hc.Stdout, sess: sess, wake: sh.WakeStdin}
			if sh.RawMode != nil {
				sh.RawMode(true)
				defer sh.RawMode(false)
			}
			if term := sess.Term; term != nil {
				prev := term.OnResize
				resized := open
				term.OnResize = func(cols, rows int) {
					if prev != nil {
						prev(cols, rows)
					}
					resized.tellResize()
				}
				defer func() { term.OnResize = prev }()
			}
			var err error
			if len(args) == 0 {
				err = pick(hc.Stderr, open.screen)
			} else {
				err = commands.Run(args, hc.Stdout, hc.Stderr, open.screen)
			}
			if err != nil {
				shell.Printf(hc.Stderr, "termanim: %v\n", err)
				return 1
			}
			return 0
		})
}

// opener makes the screens an animation draws on, each on a terminal of its
// own.
type opener struct {
	in   io.Reader
	out  io.Writer
	sess *web.Session
	wake func()

	mu  sync.Mutex
	cur *shellTty
}

// screen is a new screen, not initialized, as tcell.NewScreen's is not,
// because the animations initialize and finish their own. A finished screen
// leaves its terminal stopped, so a read it left waiting cannot take a key
// meant for the next screen.
func (o *opener) screen() (tcell.Screen, error) {
	t := &shellTty{in: o.in, out: o.out, sess: o.sess, wake: o.wake}
	o.mu.Lock()
	o.cur = t
	o.mu.Unlock()
	// The terminal answers as xterm and draws 24-bit color.
	return tcell.NewTerminfoScreenFromTty(t, tcell.OptTerm("xterm-256color"), tcell.OptColors(1<<24))
}

func (o *opener) tellResize() {
	o.mu.Lock()
	t := o.cur
	o.mu.Unlock()
	if t != nil {
		t.tellResize()
	}
}

// pick lets a name be chosen from the animations and plays it, until the
// picker itself is quit.
func pick(stderr io.Writer, open func() (tcell.Screen, error)) error {
	names := commands.Names()
	at := 0
	for {
		name, err := choose(open, names, &at)
		if err != nil {
			return err
		}
		if name == "" {
			return nil
		}
		if err := commands.Run([]string{name}, io.Discard, stderr, open); err != nil {
			return err
		}
	}
}

// choose shows the list and returns the chosen name, or "" when quit.
func choose(open func() (tcell.Screen, error), names []string, at *int) (string, error) {
	s, err := open()
	if err != nil {
		return "", err
	}
	if err := s.Init(); err != nil {
		return "", err
	}
	defer s.Fini()
	for {
		draw(s, names, *at)
		switch ev := (<-s.EventQ()).(type) {
		case *tcell.EventResize:
			s.Sync()
		case *tcell.EventKey:
			switch ev.Key() {
			case tcell.KeyUp:
				*at = (*at + len(names) - 1) % len(names)
			case tcell.KeyDown:
				*at = (*at + 1) % len(names)
			case tcell.KeyPgUp:
				*at = max(0, *at-10)
			case tcell.KeyPgDn:
				*at = min(len(names)-1, *at+10)
			case tcell.KeyHome:
				*at = 0
			case tcell.KeyEnd:
				*at = len(names) - 1
			case tcell.KeyEnter:
				return names[*at], nil
			case tcell.KeyEscape, tcell.KeyCtrlC:
				return "", nil
			case tcell.KeyRune:
				switch ev.Str() {
				case "q":
					return "", nil
				case "k":
					*at = (*at + len(names) - 1) % len(names)
				case "j", " ":
					*at = (*at + 1) % len(names)
				}
			}
		}
	}
}

func draw(s tcell.Screen, names []string, at int) {
	cols, rows := s.Size()
	s.Clear()
	head := tcell.StyleDefault.Bold(true).Foreground(color.Green)
	dim := tcell.StyleDefault.Foreground(color.Gray)
	text(s, 2, 0, "termanim: terminal animations", head)
	text(s, 2, 1, "up/down or j/k to choose, Enter to play, q or Esc in an animation returns here, q here quits", dim)
	view := rows - 3
	if view < 1 {
		return
	}
	top := max(0, min(at-view/2, len(names)-view))
	for i := 0; i < view && top+i < len(names); i++ {
		st := tcell.StyleDefault
		prefix := "  "
		if top+i == at {
			st = st.Reverse(true)
			prefix = "> "
		}
		line := prefix + names[top+i]
		for len(line) < min(cols-4, 24) {
			line += " "
		}
		text(s, 2, 3+i, line, st)
	}
	s.Show()
}

func text(s tcell.Screen, x, y int, str string, st tcell.Style) {
	for _, r := range str {
		s.SetContent(x, y, r, nil, st)
		x++
	}
}
