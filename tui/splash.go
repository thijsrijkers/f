package tui

import (
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"time"
)

const logoScale = 0.65

const designW, designH = 36, 44

const (
	empty = iota
	stemPx
	footPx
	bladePx
)

func blade(x, y, top, thick, tip float64) bool {
	fy := y - top
	if fy < 0 || fy > thick || x < 0 || x > tip {
		return false
	}
	const r = 7.0
	if x < r && fy < r && math.Hypot(r-x, r-fy) > r {
		return false
	}
	if start := tip * 0.45; x > start {
		t := (x - start) / (tip - start)
		if fy > thick*(1-t*t) {
			return false
		}
	}
	return true
}

func stem(x, y float64, inStem bool) bool {
	return inStem && y >= 8 && y <= 43-min(x, 9)*0.55
}

func classify(x, y float64, inStem bool) int {
	switch {
	case blade(x, y, 0, 11, 35) || blade(x, y, 17, 10, 28):
		return bladePx
	case stem(x, y, inStem) && y > 35:
		return footPx
	case stem(x, y, inStem):
		return stemPx
	}
	return empty
}

func classAt(x, y int, s float64) int {
	if s >= 1 {
		dx := float64(x) / s
		return classify(dx, float64(y)/s, dx >= 0 && dx <= 9)
	}
	inStem := x < int(math.Round(9.5*s))
	const n = 4
	var counts [4]int
	for i := range n {
		for j := range n {
			dx := (float64(x) + (float64(i)+0.5)/n) / s
			dy := (float64(y) + (float64(j)+0.5)/n) / s
			counts[classify(dx, dy, inStem)]++
		}
	}
	class := empty
	if counts[empty]*2 < n*n {
		for c := stemPx; c <= bladePx; c++ {
			if counts[c] > counts[class] || class == empty {
				class = c
			}
		}
	}
	return class
}

type cell struct {
	param   string // resting colour, "" when empty
	r, g, b int
	x, y    float64
	top     bool
}

func newCell(x, y int, s float64) cell {
	c := cell{x: (float64(x) + 0.5) / s, y: (float64(y) + 0.5) / s}
	switch classAt(x, y, s) {
	case stemPx:
		c.param, c.r, c.g, c.b = solidRGB(sage[1])
	case footPx:
		c.param, c.r, c.g, c.b = solidRGB(sage[0])
	case bladePx:
		t := c.x / 35
		c.param = gradient(sage[1:], t)
		c.r, c.g, c.b = gradientRGB(sage[1:], t)
		c.top = c.y < 14
	}
	return c
}

func solidRGB(i int) (string, int, int, int) {
	r, g, b := xtermRGB(i)
	return solid(i), r, g, b
}

func (c cell) toward(f float64, tr, tg, tb int) string {
	mix := func(a, b int) int { return a + int(float64(b-a)*f+0.5) }
	return rgb(mix(c.r, tr), mix(c.g, tg), mix(c.b, tb))
}

func (c cell) rest() string { return c.param }

type logo [][]cell

func newLogo(s float64) logo {
	w := int(math.Round(designW * s))
	h := int(math.Round(designH * s))
	l := make(logo, h+h%2)
	for y := range l {
		l[y] = make([]cell, w)
		for x := range l[y] {
			l[y][x] = newCell(x, y, s)
		}
	}
	return l
}

func (l logo) render(color func(cell) string, spark string) []string {
	var rows []string
	for y := 0; y < len(l); y += 2 {
		var b strings.Builder
		b.WriteString("  ")
		for x := range l[y] {
			top, bot := color(l[y][x]), color(l[y+1][x])
			switch {
			case top == "" && bot == "":
				b.WriteByte(' ')
			case bot == "":
				b.WriteString("\x1b[38;" + top + "m▀" + reset)
			case top == "":
				b.WriteString("\x1b[38;" + bot + "m▄" + reset)
			default:
				b.WriteString("\x1b[38;" + top + ";48;" + bot + "m▀" + reset)
			}
		}
		if y == 0 {
			b.WriteString(spark)
		}
		rows = append(rows, b.String())
	}
	return rows
}

const (
	fadeDur    = 450 * time.Millisecond
	fadeBand   = 12.0
	shineDur   = 420 * time.Millisecond
	shineBand  = 5.0
	shineSlant = 0.6
	sparkStep  = 55 * time.Millisecond
)

var sparkFrames = []string{"·", "✧", "✦", "✧", "·"}

func (l logo) frame(t time.Duration) ([]string, bool) {
	if t < fadeDur {
		p := float64(t) / float64(fadeDur)
		edge := p * p * p * (designH + fadeBand)
		return l.render(func(c cell) string {
			a := (edge - (designH - c.y)) / fadeBand
			switch {
			case c.param == "" || a <= 0.1:
				return ""
			case a >= 1:
				return c.param
			}
			return c.toward(1-a, 0, 0, 0)
		}, ""), false
	}
	if t -= fadeDur; t < shineDur {
		end := designW + shineSlant*14 + shineBand
		pos := -shineBand + float64(t)/float64(shineDur)*(end+shineBand)
		return l.render(func(c cell) string {
			h := 1 - math.Abs(c.x+shineSlant*c.y-pos)/shineBand
			if !c.top || h <= 0 {
				return c.param
			}
			return c.toward(h*h*0.85, 255, 255, 255)
		}, ""), false
	}
	i := int((t - shineDur) / sparkStep)
	if i >= len(sparkFrames) {
		return l.render(cell.rest, " "), true
	}
	return l.render(cell.rest, fg(solid(231), sparkFrames[i])), false
}

func Splash() {
	if !isTTY(os.Stderr) {
		return
	}
	l := newLogo(logoScale)
	out.Lock()
	start := out.lines
	out.Unlock()
	write(strings.Repeat("\n", len(l)/2))

	hideCursor()
	animating.Add(1)
	go func() {
		defer animating.Done()
		defer showCursor()
		begin := time.Now()
		tick := time.NewTicker(16 * time.Millisecond)
		defer tick.Stop()
		for {
			rows, done := l.frame(time.Since(begin))
			drawAt(start, rows)
			if done {
				return
			}
			<-tick.C
		}
	}()
}

var animating sync.WaitGroup

func Wait() { animating.Wait() }

func drawAt(start int, rows []string) {
	out.Lock()
	defer out.Unlock()
	var b strings.Builder
	fmt.Fprintf(&b, "\x1b[?2026h\x1b7\x1b[%dA\r", out.lines-start)
	for i, r := range rows {
		if i > 0 {
			b.WriteString("\x1b[B\r")
		}
		b.WriteString(r)
	}
	b.WriteString("\x1b8\x1b[?2026l")
	os.Stderr.WriteString(b.String())
}
