package tui

import (
	"fmt"
	"math"
	"os"
	"strings"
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

func pixel(x, y int, s float64) string {
	var class int
	if s >= 1 {
		dx := float64(x) / s
		class = classify(dx, float64(y)/s, dx >= 0 && dx <= 9)
	} else {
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
		if counts[empty]*2 < n*n {
			for c := stemPx; c <= bladePx; c++ {
				if counts[c] > counts[class] || class == empty {
					class = c
				}
			}
		}
	}
	switch class {
	case stemPx:
		return solid(sage[1])
	case footPx:
		return solid(sage[0])
	case bladePx:
		return gradient(sage[1:], (float64(x)+0.5)/s/35)
	}
	return ""
}

func renderArt(s float64) string {
	w := int(math.Round(designW * s))
	h := int(math.Round(designH * s))
	var b strings.Builder
	for y := 0; y < h; y += 2 {
		b.WriteString("  ")
		for x := range w {
			top, bot := pixel(x, y, s), pixel(x, y+1, s)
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
		b.WriteByte('\n')
	}
	return b.String()
}

func Splash() {
	if fi, err := os.Stderr.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return
	}
	fmt.Fprint(os.Stderr, renderArt(logoScale))
}
