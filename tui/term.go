package tui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

const (
	reset         = "\x1b[0m"
	hideCursorSeq = "\x1b[?25l"
	showCursorSeq = "\x1b[?25h"
	saveCursor    = "\x1b7"
	restoreCursor = "\x1b8"
	cursorDown    = "\x1b[B"
	clearToEnd    = "\x1b[K"
	beginFrame    = "\x1b[?2026h"
	endFrame      = "\x1b[?2026l"
)

func cursorUp(n int) string { return fmt.Sprintf("\x1b[%dA", n) }

var terminal struct {
	sync.Mutex
	lines        int
	cursorHiders int
}

func write(s string) { writeTo(os.Stderr, s) }

func writeTo(w io.Writer, s string) {
	terminal.Lock()
	defer terminal.Unlock()
	if isTTY(w) {
		terminal.lines += strings.Count(s, "\n")
	}
	io.WriteString(w, s)
}

func linesWritten() int {
	terminal.Lock()
	defer terminal.Unlock()
	return terminal.lines
}

func hideCursor() {
	terminal.Lock()
	defer terminal.Unlock()
	terminal.cursorHiders++
	if terminal.cursorHiders == 1 {
		os.Stderr.WriteString(hideCursorSeq)
	}
}

func showCursor() {
	terminal.Lock()
	defer terminal.Unlock()
	terminal.cursorHiders--
	if terminal.cursorHiders == 0 {
		os.Stderr.WriteString(showCursorSeq)
	}
}

func isTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
