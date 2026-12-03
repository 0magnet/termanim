package commands

import (
	"io"

	"github.com/gdamore/tcell/v3"
)

// screenOpener makes the screen an animation draws on. A host with a terminal
// of its own, such as a page, replaces it through Run.
var screenOpener = func() (tcell.Screen, error) { return tcell.NewScreen() }

// Run is the termanim command for a host that supplies its own output and its
// own screen, where there is no process terminal for tcell to open.
func Run(args []string, stdout, stderr io.Writer, openScreen func() (tcell.Screen, error)) error {
	screenOpener = openScreen
	RootCmd.SetArgs(args)
	RootCmd.SetOut(stdout)
	RootCmd.SetErr(stderr)
	return RootCmd.Execute()
}

// Names lists the animations, sorted.
func Names() []string { return names() }
