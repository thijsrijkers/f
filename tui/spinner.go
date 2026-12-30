package tui

import (
	"fmt"
	"math"
	"os"
	"sync"
	"time"
)

const spinnerInterval = 80 * time.Millisecond

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

type Spinner struct {
	msg      string
	tty      bool
	stop     chan struct{}
	stopped  sync.WaitGroup
	finished sync.Once
}

func Start(msg string) *Spinner {
	s := &Spinner{msg: msg, tty: isTTY(os.Stderr), stop: make(chan struct{})}
	if !s.tty {
		return s
	}
	hideCursor()
	s.stopped.Add(1)
	go s.spin()
	return s
}

func (s *Spinner) spin() {
	defer s.stopped.Done()
	ticker := time.NewTicker(spinnerInterval)
	defer ticker.Stop()
	for i := 0; ; i++ {
		pulse := 0.5 - 0.5*math.Cos(float64(i)*0.25)
		glyph := fg(gradient(bladeColors, pulse), spinnerFrames[i%len(spinnerFrames)])
		write(fmt.Sprintf("\r%s %s%s", glyph, fg(runningColor, s.msg), clearToEnd))
		select {
		case <-s.stop:
			return
		case <-ticker.C:
		}
	}
}

func (s *Spinner) Done(msg string) { s.finish(fg(successColor, "✓"), msg) }

func (s *Spinner) Fail(msg string) { s.finish(fg(failColor, "✗"), msg) }

func (s *Spinner) finish(symbol, msg string) {
	s.finished.Do(func() {
		if !s.tty {
			write(msg + "\n")
			return
		}
		close(s.stop)
		s.stopped.Wait()
		write(fmt.Sprintf("\r%s %s%s\n", symbol, msg, clearToEnd))
		showCursor()
	})
}
