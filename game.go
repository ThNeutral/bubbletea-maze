package main

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type game struct {
	mainCharacter         *character
	mainCharacterPosition int

	enemies map[int]*character
	cells   []bool
	width   int

	exitPos int

	items         map[int]*item
	pickedUpItems map[*item]bool

	locks map[int]*item

	isWin bool

	tideCol     int
	tideDelay   int
	tideCounter int
}

func (g *game) isLose() bool {
	return g.mainCharacter.hp <= 0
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
	var newPos int
	switch key {
	case "w":
		newPos = g.mainCharacterPosition - g.width
	case "s":
		newPos = g.mainCharacterPosition + g.width
	case "d":
		newPos = g.mainCharacterPosition + 1
	case "a":
		newPos = g.mainCharacterPosition - 1
	default:
		panic(key)
	}

	g.tideCounter += 1
	if g.tideCounter > g.tideDelay {
		g.tideCounter = 0
		g.tideCol += 1
	}

	if lock, ok := g.locks[newPos]; ok {
		if picked, ok := g.pickedUpItems[lock]; picked && ok {
			g.cells[newPos] = true
			delete(g.locks, newPos)
		}
	}

	if g.exitPos == newPos {
		g.isWin = true
		g.cells[newPos] = true
	}

	if enemy, ok := g.enemies[newPos]; ok {
		g.mainCharacter.hp -= enemy.hp
		delete(g.enemies, newPos)
	}

	if !g.validateNewPosition(g.mainCharacterPosition, newPos) {
		return
	}

	if newPos%g.width <= g.tideCol {
		g.mainCharacter.hp = -1
	}

	g.mainCharacterPosition = newPos

	if item, ok := g.items[g.mainCharacterPosition]; ok {
		g.pickedUpItems[item] = true
	}
}

func (g *game) RenderMap() string {
	sb := strings.Builder{}

	for i, cell := range g.cells {
		col := i % g.width
		if col == g.tideCol {
			sb.WriteRune('|')
		} else if enemy, ok := g.enemies[i]; ok {
			sb.WriteRune(enemy.char)
		} else if lock, ok := g.locks[i]; ok {
			sb.WriteRune(lock.char)
		} else if i == g.exitPos {
			sb.WriteRune('E')
		} else if i == g.mainCharacterPosition {
			sb.WriteRune(g.mainCharacter.char)
		} else if char, ok := g.enemies[i]; ok {
			sb.WriteRune(char.char)
		} else if !cell {
			sb.WriteString("#")
		} else {
			if item, ok := g.items[i]; ok {
				if picked, ok := g.pickedUpItems[item]; !picked && ok {
					sb.WriteRune(item.char)
				} else {
					sb.WriteString(" ")
				}
			} else {
				sb.WriteString(" ")
			}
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
	sb.WriteString(strings.Repeat(full, int(math.Max(float64(g.mainCharacter.hp), 0))))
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
	sb.WriteRune('\n')

	sb.WriteString("Items\n")
	sb.WriteString("\tCollected:")
	for item, pickedUp := range g.pickedUpItems {
		if pickedUp {
			sb.WriteRune(' ')
			sb.WriteRune(item.char)
		}
	}
	sb.WriteString("\n\tNot Collected:")
	for _, item := range g.items {
		if picked, ok := g.pickedUpItems[item]; picked && ok {
			continue
		}

		sb.WriteRune(' ')
		sb.WriteString(
			lipgloss.
				NewStyle().
				Foreground(lipgloss.Color("#999")).
				Render(string(item.char)),
		)
	}

	sb.WriteString("\n\nControls\n\tMovement: WASD\n\tExit: Ctrl+C\n\tAttack by touching enemy")

	return sb.String()
}
