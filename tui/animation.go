package tui

import (
	"math"
	"time"
)

const (
	frameInterval = 16 * time.Millisecond

	fadeDuration = 450 * time.Millisecond
	fadeBand     = 12.0

	shineDuration = 420 * time.Millisecond
	shineWidth    = 5.0
	shineSlant    = 0.6
	shineStrength = 0.85

	sparkleStep = 55 * time.Millisecond
)

var sparkleFrames = []string{"·", "✧", "✦", "✧", "·"}

func (l logo) frame(elapsed time.Duration) (rows []string, done bool) {
	if elapsed < fadeDuration {
		return l.fadeIn(fraction(elapsed, fadeDuration)), false
	}
	elapsed -= fadeDuration
	if elapsed < shineDuration {
		return l.shine(fraction(elapsed, shineDuration)), false
	}
	step := int((elapsed - shineDuration) / sparkleStep)
	if step >= len(sparkleFrames) {
		return l.render(cell.restingColor, " "), true
	}
	return l.render(cell.restingColor, fg(sparkleColor, sparkleFrames[step])), false
}

func fraction(elapsed, total time.Duration) float64 {
	return float64(elapsed) / float64(total)
}

func (l logo) fadeIn(progress float64) []string {
	edge := math.Pow(progress, 3) * (designHeight + fadeBand)
	return l.render(func(c cell) string {
		opacity := (edge - (designHeight - c.y)) / fadeBand
		switch {
		case c.color == "" || opacity <= 0.1:
			return ""
		case opacity >= 1:
			return c.color
		}
		return c.blend(black, 1-opacity)
	}, "")
}

func (l logo) shine(progress float64) []string {
	start := -shineWidth
	end := designWidth + shineSlant*topBladeBottom + shineWidth
	center := start + progress*(end-start)
	return l.render(func(c cell) string {
		highlight := 1 - math.Abs(c.x+shineSlant*c.y-center)/shineWidth
		if !c.inTopBlade || highlight <= 0 {
			return c.color
		}
		return c.blend(white, highlight*highlight*shineStrength)
	}, "")
}
