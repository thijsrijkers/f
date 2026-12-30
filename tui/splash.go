package tui

import (
	"os"
	"strings"
	"sync"
	"time"
)

var animating sync.WaitGroup

func Splash() {
	if !isTTY(os.Stderr) {
		return
	}
	l := newLogo(logoScale)
	firstLine := linesWritten()
	write(strings.Repeat("\n", l.rowCount()))

	hideCursor()
	animating.Add(1)
	go animate(l, firstLine)
}

func Wait() { animating.Wait() }

func animate(l logo, firstLine int) {
	defer animating.Done()
	defer showCursor()

	start := time.Now()
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()
	for {
		rows, done := l.frame(time.Since(start))
		drawAt(firstLine, rows)
		if done {
			return
		}
		<-ticker.C
	}
}

func drawAt(firstLine int, rows []string) {
	terminal.Lock()
	defer terminal.Unlock()

	var b strings.Builder
	b.WriteString(beginFrame + saveCursor + cursorUp(terminal.lines-firstLine) + "\r")
	for i, row := range rows {
		if i > 0 {
			b.WriteString(cursorDown + "\r")
		}
		b.WriteString(row)
	}
	b.WriteString(restoreCursor + endFrame)
	os.Stderr.WriteString(b.String())
}
