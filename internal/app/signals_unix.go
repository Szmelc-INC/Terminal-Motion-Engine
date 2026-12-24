//go:build unix

package app

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/Szmelc-INC/Terminal-Motion-Engine/internal/tty"
)

// quitSignals end playback.
var quitSignals = []os.Signal{syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT}

// watchResize reports changes of the terminal size; here the kernel sends
// SIGWINCH. Call stop when done.
func watchResize(*tty.Terminal) (resized <-chan struct{}, stop func()) {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGWINCH)
	out, done := make(chan struct{}, 1), make(chan struct{})
	go func() {
		for {
			select {
			case <-sig:
				select {
				case out <- struct{}{}:
				default: // one pending resize is enough
				}
			case <-done:
				return
			}
		}
	}()
	return out, func() { signal.Stop(sig); close(done) }
}
