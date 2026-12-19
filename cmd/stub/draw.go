package main

import (
	"math"
	"strings"
	"unicode"
)

// Couleur de la pastille par défaut (mêmes teintes que sur le site).
func hsl(h, s, l float64) (byte, byte, byte) {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return byte((r + m) * 255), byte((g + m) * 255), byte((b + m) * 255)
}

func inRounded(x, y, size, rad int) bool {
	cx, cy := x, y
	if x < rad {
		cx = rad
	} else if x >= size-rad {
		cx = size - rad - 1
	}
	if y < rad {
		cy = rad
	} else if y >= size-rad {
		cy = size - rad - 1
	}
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= rad*rad
}

func initials(name string) string {
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			if b.Len() >= 2 {
				break
			}
		}
	}
	if b.Len() == 0 {
		return "?"
	}
	return b.String()
}
