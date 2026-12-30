package tui

import (
	"fmt"
	"os"
)

var sage = []int{23, 65, 71, 72, 108, 114, 151}

var (
	successColor = solid(sage[5])
	failColor    = solid(174)
	runningColor = solid(252) 
)

var trueColor = os.Getenv("COLORTERM") == "truecolor" || os.Getenv("COLORTERM") == "24bit"

func xtermRGB(i int) (r, g, b int) {
	if i >= 232 {
		v := 8 + (i-232)*10
		return v, v, v
	}
	lv := []int{0, 95, 135, 175, 215, 255}
	i -= 16
	return lv[i/36], lv[(i/6)%6], lv[i%6]
}

func solid(i int) string { return fmt.Sprintf("5;%d", i) }

func gradient(stops []int, t float64) string {
	t = max(0, min(1, t))
	if !trueColor {
		return solid(stops[min(len(stops)-1, int(t*float64(len(stops))))])
	}
	u := t * float64(len(stops)-1)
	i := min(len(stops)-2, int(u))
	f := u - float64(i)
	r0, g0, b0 := xtermRGB(stops[i])
	r1, g1, b1 := xtermRGB(stops[i+1])
	mix := func(a, b int) int { return a + int(float64(b-a)*f+0.5) }
	return fmt.Sprintf("2;%d;%d;%d", mix(r0, r1), mix(g0, g1), mix(b0, b1))
}

func fg(param, s string) string { return "\x1b[38;" + param + "m" + s + reset }
