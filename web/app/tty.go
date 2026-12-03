//go:build js && wasm

package app

import (
	"io"
	"sync"
	"sync/atomic"

	"github.com/gdamore/tcell/v3/tty"

	"github.com/0magnet/websh/web"
)

// shellTty is tcell's terminal, which here is the shell's own stdio. Raw mode
// is the shell's, and the size comes from the terminal the shell is mounted
// on, so start, stop and drain have nothing to do.
type shellTty struct {
	in   io.Reader
	out  io.Writer
	sess *web.Session

	// wake makes a Read waiting on in return with nothing, which is how a
	// finished screen lets go of the keys the next one wants.
	wake    func()
	stopped atomic.Bool

	mu     sync.Mutex
	resize chan<- bool
}

func (t *shellTty) Start() error {
	t.stopped.Store(false)
	return nil
}

func (t *shellTty) Stop() error { return t.release() }

// Drain is asked to release a blocked reader, which tcell waits on before it
// stops the terminal, so it has to be the one that wakes it.
func (t *shellTty) Drain() error { return t.release() }

func (t *shellTty) release() error {
	t.stopped.Store(true)
	if t.wake != nil {
		t.wake()
	}
	return nil
}
func (t *shellTty) Close() error { return nil }

func (t *shellTty) NotifyResize(ch chan<- bool) {
	t.mu.Lock()
	t.resize = ch
	t.mu.Unlock()
}

// tellResize wakes tcell without blocking, since it runs on the JS event loop.
func (t *shellTty) tellResize() {
	t.mu.Lock()
	ch := t.resize
	t.mu.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- true:
	default:
	}
}

// Read refuses once stopped. A read left waiting by a finished screen would
// otherwise take the first key typed for the next one.
func (t *shellTty) Read(p []byte) (int, error) {
	for {
		if t.stopped.Load() {
			return 0, io.EOF
		}
		n, err := t.in.Read(p)
		if n == 0 && err == nil {
			continue
		}
		return n, err
	}
}

func (t *shellTty) Write(p []byte) (int, error) { return t.out.Write(p) }

func (t *shellTty) WindowSize() (tty.WindowSize, error) {
	size := tty.WindowSize{Width: 80, Height: 24}
	if t.sess != nil && t.sess.Term != nil {
		if c := t.sess.Term.Core.Cols(); c > 0 {
			size.Width = c
		}
		if r := t.sess.Term.Core.Rows(); r > 0 {
			size.Height = r
		}
	}
	return size, nil
}
