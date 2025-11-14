package main

import (
	"strings"
)

type game struct {
	mainCharacter         *character
	mainCharacterPosition int

	enemies map[int]*character
	cells   []bool
	width   int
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

func (g *game) validateNewPosition(oldPos, newPos int) bool {
	if newPos < 0 || newPos >= len(g.cells) || newPos == oldPos {
		return false
	}

	width := g.width

	oldRow := oldPos / width
	oldCol := oldPos % width
	newRow := newPos / width
	newCol := newPos % width

	rowDiff := oldRow - newRow
	if rowDiff < 0 {
		rowDiff = -rowDiff
	}
	if rowDiff > 1 {
		return false
	}

	colDiff := oldCol - newCol
	if colDiff < 0 {
		colDiff = -colDiff
	}
	if colDiff > 1 {
		return false
	}

	if !g.cells[newPos] {
		return false
	}

	return true
}

func (g *game) HandleInput(key string) {
	switch key {
	case "w":
		newPos := g.mainCharacterPosition - g.width
		if g.validateNewPosition(g.mainCharacterPosition, newPos) {
			g.mainCharacterPosition = newPos
		}
	case "s":
		newPos := g.mainCharacterPosition + g.width
		if g.validateNewPosition(g.mainCharacterPosition, newPos) {
			g.mainCharacterPosition = newPos
		}
	case "d":
		newPos := g.mainCharacterPosition + 1
		if g.validateNewPosition(g.mainCharacterPosition, newPos) {
			g.mainCharacterPosition = newPos
		}
	case "a":
		newPos := g.mainCharacterPosition - 1
		if g.validateNewPosition(g.mainCharacterPosition, newPos) {
			g.mainCharacterPosition = newPos
		}
	default:
		panic(key)
	}
}

func (g *game) RenderMap() string {
	sb := strings.Builder{}

	for i, cell := range g.cells {
		if i == g.mainCharacterPosition {
			sb.WriteRune(g.mainCharacter.char)
		} else if char, ok := g.enemies[i]; ok {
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

	sb.WriteString("Main Character HP\n")
	missingHP := g.mainCharacter.maxHP - g.mainCharacter.hp
	sb.WriteRune(g.mainCharacter.char)
	sb.WriteRune(' ')
	sb.WriteString(strings.Repeat(full, g.mainCharacter.hp))
	sb.WriteString(strings.Repeat(hollow, missingHP))
	sb.WriteString("\n\n")

	sb.WriteString("Enemies HPs\n")
	for _, char := range g.enemies {
		missingHP := char.maxHP - char.hp

		sb.WriteRune(char.char)
		sb.WriteRune(' ')
		sb.WriteString(strings.Repeat(full, char.hp))
		sb.WriteString(strings.Repeat(hollow, missingHP))
		sb.WriteRune('\n')
	}

	return sb.String()
}
