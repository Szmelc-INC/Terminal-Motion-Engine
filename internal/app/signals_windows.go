package app

import (
	"os"
	"syscall"
	"time"

	"github.com/Szmelc-INC/Terminal-Motion-Engine/internal/tty"
)

// quitSignals end playback.
var quitSignals = []os.Signal{os.Interrupt, syscall.SIGTERM}

// watchResize reports changes of the console size. Windows has no SIGWINCH,
// so the size is checked a few times a second. Call stop when done.
func watchResize(t *tty.Terminal) (resized <-chan struct{}, stop func()) {
	out, done := make(chan struct{}, 1), make(chan struct{})
	go func() {
		cols, rows, _ := t.Size()
		tick := time.NewTicker(250 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				c, r, _ := t.Size()
				if c == cols && r == rows {
					continue
				}
				cols, rows = c, r
				select {
				case out <- struct{}{}:
				default: // one pending resize is enough
				}
			case <-done:
				return
			}
		}
	}()
	return out, func() { close(done) }
}
