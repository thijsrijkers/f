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
	if fi, err := os.Stderr.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		s.tty = true
	}
	if !s.tty {
		fmt.Fprintln(os.Stderr, msg)
		return s
	}
	fmt.Fprint(os.Stderr, "\x1b[?25l")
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
		fmt.Fprintf(os.Stderr, "\r%s %s\x1b[K", glyph, fg(runningColor, s.msg))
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
			fmt.Fprintln(os.Stderr, msg)
			return
		}
		close(s.stop)
		s.wg.Wait()
		fmt.Fprintf(os.Stderr, "\r%s %s\x1b[K\n\x1b[?25h", symbol, msg)
	})
}
