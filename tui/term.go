package tui

import (
	"io"
	"os"
	"strings"
	"sync"
)

var out struct {
	sync.Mutex
	lines  int
	hiders int // how many animations currently need the cursor hidden
}

func write(s string) { writeTo(os.Stderr, s) }

func writeTo(w io.Writer, s string) {
	out.Lock()
	defer out.Unlock()
	if isTTY(w) {
		out.lines += strings.Count(s, "\n")
	}
	io.WriteString(w, s)
}

func hideCursor() {
	out.Lock()
	defer out.Unlock()
	if out.hiders++; out.hiders == 1 {
		os.Stderr.WriteString("\x1b[?25l")
	}
}

func showCursor() {
	out.Lock()
	defer out.Unlock()
	if out.hiders--; out.hiders == 0 {
		os.Stderr.WriteString("\x1b[?25h")
	}
}

func isTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
