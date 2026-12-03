//go:build js && wasm

package canvas

import (
	"sync/atomic"
	"syscall/js"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/0magnet/termanim/internal/simscreen"
)

// slow is an animation whose frame takes longer than the tick, as plasma does
// on a large screen.
type slow struct{}

func (slow) Resize(int, int) {}
func (slow) Frame(_ tcell.Screen, _, _ int, _ float64) {
	for end := time.Now().Add(60 * time.Millisecond); time.Now().Before(end); {
	}
}

// Under js/wasm the page only runs when every goroutine has blocked. A frame
// loop that never blocks starves it, so a timer set in the page never fires
// and the tab is frozen. This runs a loop of slow frames and asks the page for
// a turn.
func TestSlowFramesLeaveTheEventLoopTurns(t *testing.T) {
	screen := simscreen.NewScreen()
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()

	var turns atomic.Int32
	tick := js.FuncOf(func(js.Value, []js.Value) any { turns.Add(1); return nil })
	defer tick.Release()
	for i := 1; i <= 10; i++ {
		js.Global().Call("setTimeout", tick, i*20)
	}

	done := make(chan error, 1)
	go func() { done <- RunCells(screen, slow{}, Options{FPS: 60}) }()
	time.Sleep(1500 * time.Millisecond)
	if got := turns.Load(); got == 0 {
		t.Fatal("the page never ran: the frame loop did not hand the thread back")
	}
	screen.Fini()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
