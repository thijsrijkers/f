package tui

import (
	"os"
	"strings"
	"sync"
)

var out struct {
	sync.Mutex
	lines int
}

func write(s string) {
	out.Lock()
	defer out.Unlock()
	out.lines += strings.Count(s, "\n")
	os.Stderr.WriteString(s)
}

func isTTY() bool {
	fi, err := os.Stderr.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
