//go:build js && wasm

package app

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0magnet/termanim/commands"
)

// typed is the shell's stdin as websh gives it to a command: keys in order, and
// a wake that makes a waiting Read return with nothing.
type typed struct {
	mu    sync.Mutex
	more  *sync.Cond
	items [][]byte
}

func newTyped() *typed {
	q := &typed{}
	q.more = sync.NewCond(&q.mu)
	return q
}

func (q *typed) push(b []byte) {
	q.mu.Lock()
	q.items = append(q.items, b)
	q.mu.Unlock()
	q.more.Signal()
}

func (q *typed) wake() { q.push(nil) }

func (q *typed) Read(p []byte) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 {
		q.more.Wait()
	}
	b := q.items[0]
	q.items = q.items[1:]
	return copy(p, b), nil
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// keysThen types the keys one at a time and waits for run to return.
func keysThen(t *testing.T, keys []string, run func(o *opener, stderr io.Writer) error) string {
	t.Helper()
	in := newTyped()
	out := &lockedBuffer{}
	var stderr bytes.Buffer
	o := &opener{in: in, out: out, wake: in.wake}
	done := make(chan error, 1)
	go func() { done <- run(o, &stderr) }()
	go func() {
		for _, k := range keys {
			time.Sleep(1500 * time.Millisecond)
			in.push([]byte(k))
		}
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run: %v (stderr %q)", err, stderr.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("did not finish; drew %d bytes", len(out.String()))
	}
	return out.String()
}

// The picker, an animation, the picker again, another animation, then quit,
// which is what the page does for Enter, q, Enter, q, q.
func TestPickerPlaysAnimationsTwice(t *testing.T) {
	out := keysThen(t, []string{"\r", "q", "\r", "q", "q"}, func(o *opener, stderr io.Writer) error {
		return pick(stderr, o.screen)
	})
	if n := strings.Count(out, "\x1b[?1049h"); n != 5 {
		t.Errorf("screens entered %d times, want 5: picker, animation, picker, animation, picker", n)
	}
	if !strings.Contains(out, "termanim: terminal animations") {
		t.Error("the picker was never drawn")
	}
}

// termanim NAME typed at the prompt after the picker, with the key that quits
// each of them arriving after the one before has finished.
func TestAnimationAtThePromptAfterThePicker(t *testing.T) {
	out := keysThen(t, []string{"q", "q"}, func(o *opener, stderr io.Writer) error {
		if err := pick(stderr, o.screen); err != nil {
			return err
		}
		return commands.Run([]string{"matrix"}, io.Discard, stderr, o.screen)
	})
	if n := strings.Count(out, "\x1b[?1049h"); n != 2 {
		t.Errorf("screens entered %d times, want 2", n)
	}
}
