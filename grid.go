package main

import (
	"strings"
)

type grid struct {
	cells []bool
	width int
}

func (g *grid) height() int {
	return len(g.cells) / g.width
}

func (g *grid) getCoords(i int) (x, y int) {
	x = i % g.width
	y = i / g.width
	return x, y
}

func (g *grid) getIndex(x, y int) int {
	height := len(g.cells) / g.width
	if x < 0 || x >= g.width || y < 0 || y >= height {
		return -1
	}
	return y*g.width + x
}

func (g *grid) Render() string {
	sb := strings.Builder{}

	for i, cell := range g.cells {
		if !cell {
			sb.WriteString("#")
		} else {
			sb.WriteString(" ")
		}

		if (i+1)%g.width == 0 && (i+1) < len(g.cells) {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}
