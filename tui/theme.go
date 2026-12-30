package tui

import (
	"fmt"
	"os"
)

var sage = []int{23, 65, 71, 72, 108, 114, 151}

var (
	footColor   = sage[0]
	stemColor   = sage[1]
	bladeColors = sage[1:]

	highlightColor = solid(sage[5])
	successColor   = highlightColor
	failColor      = solid(174)
	runningColor   = solid(252)
	sparkleColor   = solid(231)
)

var trueColor = os.Getenv("COLORTERM") == "truecolor" || os.Getenv("COLORTERM") == "24bit"

type rgbColor struct{ r, g, b int }

var (
	black = rgbColor{0, 0, 0}
	white = rgbColor{255, 255, 255}
)

var cubeLevels = []int{0, 95, 135, 175, 215, 255}

func xtermRGB(i int) rgbColor {
	if i >= 232 {
		v := 8 + (i-232)*10
		return rgbColor{v, v, v}
	}
	i -= 16
	return rgbColor{cubeLevels[i/36], cubeLevels[(i/6)%6], cubeLevels[i%6]}
}

func (c rgbColor) mix(to rgbColor, amount float64) rgbColor {
	blend := func(a, b int) int { return a + int(float64(b-a)*amount+0.5) }
	return rgbColor{blend(c.r, to.r), blend(c.g, to.g), blend(c.b, to.b)}
}

func (c rgbColor) param() string {
	if trueColor {
		return fmt.Sprintf("2;%d;%d;%d", c.r, c.g, c.b)
	}
	return solid(16 + 36*nearestLevel(c.r) + 6*nearestLevel(c.g) + nearestLevel(c.b))
}

func nearestLevel(v int) int {
	best := 0
	for i, level := range cubeLevels {
		if abs(level-v) < abs(cubeLevels[best]-v) {
			best = i
		}
	}
	return best
}

func abs(v int) int { return max(v, -v) }

func solid(i int) string { return fmt.Sprintf("5;%d", i) }

func gradient(stops []int, t float64) string {
	t = max(0, min(1, t))
	if !trueColor {
		return solid(stops[min(len(stops)-1, int(t*float64(len(stops))))])
	}
	return gradientRGB(stops, t).param()
}

func gradientRGB(stops []int, t float64) rgbColor {
	t = max(0, min(1, t))
	u := t * float64(len(stops)-1)
	i := min(len(stops)-2, int(u))
	return xtermRGB(stops[i]).mix(xtermRGB(stops[i+1]), u-float64(i))
}

func fg(param, s string) string { return "\x1b[38;" + param + "m" + s + reset }

func fgBg(fgParam, bgParam, s string) string {
	return "\x1b[38;" + fgParam + ";48;" + bgParam + "m" + s + reset
}
