//go:build unix

package tty

import (
	"os"

	"golang.org/x/sys/unix"
)

// prepareOutput has nothing to do: Unix terminals understand escape codes.
func prepareOutput(*os.File) func() { return func() {} }

// Size returns the grid size and the width/height ratio of one cell. The
// ratio is 0 when the terminal does not report its pixel size.
func (t *Terminal) Size() (cols, rows int, cellAspect float64) {
	ws, err := unix.IoctlGetWinsize(int(t.out.Fd()), unix.TIOCGWINSZ)
	if err != nil || ws.Col == 0 || ws.Row == 0 {
		return 80, 24, 0
	}
	cols, rows = int(ws.Col), int(ws.Row)
	if ws.Xpixel > 0 && ws.Ypixel > 0 {
		cellAspect = (float64(ws.Xpixel) / float64(ws.Col)) / (float64(ws.Ypixel) / float64(ws.Row))
	}
	return
}
