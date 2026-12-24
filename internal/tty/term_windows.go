package tty

import (
	"os"

	"golang.org/x/sys/windows"
	"golang.org/x/term"
)

// prepareOutput makes the Windows console interpret escape codes (colours,
// cursor moves, the alternate screen) and returns what undoes it. term.MakeRaw
// already does the same for input.
func prepareOutput(f *os.File) func() {
	h := windows.Handle(f.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil {
		return func() {}
	}
	want := mode | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING | windows.DISABLE_NEWLINE_AUTO_RETURN
	if windows.SetConsoleMode(h, want) != nil {
		return func() {}
	}
	return func() { windows.SetConsoleMode(h, mode) }
}

// Size returns the grid size. The console does not report its pixel size, so
// the cell ratio is 0 and callers use their default.
func (t *Terminal) Size() (cols, rows int, cellAspect float64) {
	cols, rows, err := term.GetSize(int(t.out.Fd()))
	if err != nil || cols == 0 || rows == 0 {
		return 80, 24, 0
	}
	return cols, rows, 0
}
