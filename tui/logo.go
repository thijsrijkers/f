package tui

import (
	"math"
	"strings"
)

const (
	logoScale                 = 0.65
	designWidth, designHeight = 36, 44
)

type blade struct{ top, thickness, tip float64 }

var (
	topBlade    = blade{top: 0, thickness: 11, tip: 35}
	middleBlade = blade{top: 17, thickness: 10, tip: 28}
)

var topBladeBottom = (topBlade.top + topBlade.thickness + middleBlade.top) / 2

const (
	stemWidth    = 9.0
	stemTop      = 8.0
	stemBottom   = 43.0
	footTop      = 35.0
	footSlant    = 0.55
	cornerRadius = 7.0
	taperStart   = 0.45
)

func (b blade) contains(x, y float64) bool {
	fy := y - b.top
	if fy < 0 || fy > b.thickness || x < 0 || x > b.tip {
		return false
	}
	if x < cornerRadius && fy < cornerRadius && math.Hypot(cornerRadius-x, cornerRadius-fy) > cornerRadius {
		return false
	}
	start := b.tip * taperStart
	if x <= start {
		return true
	}
	t := (x - start) / (b.tip - start)
	return fy <= b.thickness*(1-t*t)
}

func inStem(x, y float64) bool {
	return y >= stemTop && y <= stemBottom-min(x, stemWidth)*footSlant
}

type part int

const (
	nothing part = iota
	stemPart
	footPart
	bladePart
)

func partAt(x, y float64, withinStem bool) part {
	switch {
	case topBlade.contains(x, y) || middleBlade.contains(x, y):
		return bladePart
	case withinStem && inStem(x, y) && y > footTop:
		return footPart
	case withinStem && inStem(x, y):
		return stemPart
	}
	return nothing
}

func partOfPixel(x, y int, scale float64) part {
	if scale >= 1 {
		dx := float64(x) / scale
		return partAt(dx, float64(y)/scale, dx >= 0 && dx <= stemWidth)
	}

	withinStem := x < int(math.Round((stemWidth+0.5)*scale))
	const samples = 4
	var counts [4]int
	for i := range samples {
		for j := range samples {
			dx := (float64(x) + (float64(i)+0.5)/samples) / scale
			dy := (float64(y) + (float64(j)+0.5)/samples) / scale
			counts[partAt(dx, dy, withinStem)]++
		}
	}
	if counts[nothing]*2 >= samples*samples {
		return nothing
	}
	best := stemPart
	for p := footPart; p <= bladePart; p++ {
		if counts[p] > counts[best] {
			best = p
		}
	}
	return best
}

type cell struct {
	color      string
	rgb        rgbColor
	x, y       float64
	inTopBlade bool
}

func newCell(x, y int, scale float64) cell {
	c := cell{x: (float64(x) + 0.5) / scale, y: (float64(y) + 0.5) / scale}
	switch partOfPixel(x, y, scale) {
	case stemPart:
		c.color, c.rgb = solid(stemColor), xtermRGB(stemColor)
	case footPart:
		c.color, c.rgb = solid(footColor), xtermRGB(footColor)
	case bladePart:
		t := c.x / topBlade.tip
		c.color, c.rgb = gradient(bladeColors, t), gradientRGB(bladeColors, t)
		c.inTopBlade = c.y < topBladeBottom
	}
	return c
}

func (c cell) restingColor() string { return c.color }

func (c cell) blend(to rgbColor, amount float64) string { return c.rgb.mix(to, amount).param() }

type logo [][]cell

func newLogo(scale float64) logo {
	width := int(math.Round(designWidth * scale))
	height := int(math.Round(designHeight * scale))
	l := make(logo, height+height%2)
	for y := range l {
		l[y] = make([]cell, width)
		for x := range l[y] {
			l[y][x] = newCell(x, y, scale)
		}
	}
	return l
}

func (l logo) rowCount() int { return len(l) / 2 }

func (l logo) render(colorOf func(cell) string, sparkle string) []string {
	rows := make([]string, 0, l.rowCount())
	for y := 0; y < len(l); y += 2 {
		var b strings.Builder
		b.WriteString("  ")
		for x := range l[y] {
			b.WriteString(halfBlock(colorOf(l[y][x]), colorOf(l[y+1][x])))
		}
		if y == 0 {
			b.WriteString(sparkle)
		}
		rows = append(rows, b.String())
	}
	return rows
}

func halfBlock(top, bottom string) string {
	switch {
	case top == "" && bottom == "":
		return " "
	case bottom == "":
		return fg(top, "▀")
	case top == "":
		return fg(bottom, "▄")
	}
	return fgBg(top, bottom, "▀")
}
