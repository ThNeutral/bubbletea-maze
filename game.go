package main

import (
	"strings"
)

type game struct {
	characters map[int]*character
	cells      []bool
	width      int
}

func (g *game) height() int {
	return len(g.cells) / g.width
}

func (g *game) getCoords(i int) (x, y int) {
	x = i % g.width
	y = i / g.width
	return x, y
}

func (g *game) getIndex(x, y int) int {
	height := len(g.cells) / g.width
	if x < 0 || x >= g.width || y < 0 || y >= height {
		return -1
	}
	return y*g.width + x
}

func (g *game) RenderMap() string {
	sb := strings.Builder{}

	for i, cell := range g.cells {
		if char, ok := g.characters[i]; ok {
			sb.WriteRune(char.char)
		} else if !cell {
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

func (g *game) RenderSideBar() string {
	const full = "█"
	const hollow = "░"

	sb := strings.Builder{}

	for _, char := range g.characters {
		missingHP := char.maxHP - char.hp

		sb.WriteRune(char.char)
		sb.WriteRune(' ')
		sb.WriteString(strings.Repeat(full, char.hp))
		sb.WriteString(strings.Repeat(hollow, missingHP))
		sb.WriteRune('\n')
	}

	return sb.String()
}
