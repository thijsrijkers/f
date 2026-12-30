package tui

import (
	"fmt"
	"math"
	"os"
	"sync"
	"time"
)

const reset = "\x1b[0m"

var frames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

type Spinner struct {
	msg  string
	tty  bool
	stop chan struct{}
	wg   sync.WaitGroup
	once sync.Once
}

func Start(msg string) *Spinner {
	s := &Spinner{msg: msg, stop: make(chan struct{})}
	s.tty = isTTY(os.Stderr)
	if !s.tty {
		write(msg + "\n")
		return s
	}
	hideCursor()
	s.wg.Add(1)
	go s.run()
	return s
}

func (s *Spinner) run() {
	defer s.wg.Done()
	t := time.NewTicker(80 * time.Millisecond)
	defer t.Stop()
	for i := 0; ; i++ {
		pulse := 0.5 - 0.5*math.Cos(float64(i)*0.25)
		glyph := fg(gradient(sage[1:], pulse), frames[i%len(frames)])
		write(fmt.Sprintf("\r%s %s\x1b[K", glyph, fg(runningColor, s.msg)))
		select {
		case <-s.stop:
			return
		case <-t.C:
		}
	}
}

func (s *Spinner) Done(msg string) { s.finish(fg(successColor, "✓"), msg) }

func (s *Spinner) Fail(msg string) { s.finish(fg(failColor, "✗"), msg) }

func (s *Spinner) finish(symbol, msg string) {
	s.once.Do(func() {
		if !s.tty {
			write(msg + "\n")
			return
		}
		close(s.stop)
		s.wg.Wait()
		write(fmt.Sprintf("\r%s %s\x1b[K\n", symbol, msg))
		showCursor()
	})
}
