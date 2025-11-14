package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var borderStyle = lipgloss.NewStyle().
	Border(lipgloss.ASCIIBorder()).
	BorderForeground(lipgloss.Color("240"))

type model struct {
	size Size
	game *game
}

func initialModel() model {
	const width = 70
	const height = 20

	cells := make([]bool, width*height)

	columnsToOpen := []int{13, 52, 64}

	for _, col := range columnsToOpen {
		for i := range height {
			index := i*width + col
			cells[index] = true
		}
	}

	exitRow := 12
	exitPos := (exitRow+1)*width - 1

	rowsToOpen := []int{5, 12, 18}
	for _, row := range rowsToOpen {
		for col := range width {
			if col == width-1 && row != exitRow {
				continue
			}
			index := row*width + col
			cells[index] = true
		}
	}

	cells[exitPos] = false
	cells[exitPos-1] = false
	cells[exitPos-2] = false
	cells[exitPos-3] = false

	char := &character{
		hp:    10,
		maxHP: 15,

		char: 'M',
	}

	oItem := &item{char: 'O'}
	xItem := &item{char: 'X'}
	kItem := &item{char: 'K'}

	game := &game{
		cells: cells,
		width: width,

		mainCharacterPosition: 5 * width,
		mainCharacter:         char,

		exitPos: exitPos,

		items: map[int]*item{
			13:                    oItem,
			52:                    xItem,
			64 + (height-1)*width: kItem,
		},

		locks: map[int]*item{
			exitPos - 1: oItem,
			exitPos - 2: xItem,
			exitPos - 3: kItem,
		},

		pickedUpItems: map[*item]bool{
			oItem: false,
			xItem: false,
			kItem: false,
		},

		enemies: map[int]*character{
			5*width + 20: {
				char: '1',

				maxHP: 6,
				hp:    6,
			},
			12*width + 60: {
				char: '2',

				maxHP: 6,
				hp:    6,
			},
		},
	}

	return model{
		game: game,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch ch := msg.String(); ch {
		case "ctrl+c":
			return m, tea.Quit
		case "w", "s", "d", "a":
			if m.game.isWin || m.game.isLose() {
				return m, nil
			}
			m.game.HandleInput(ch)
			return m, nil
		}
	case tea.WindowSizeMsg:
		m.size.Height = msg.Height
		m.size.Width = msg.Width
		return m, nil
	}

	return m, nil
}

func (m model) View() string {
	h, v := borderStyle.GetFrameSize()

	mainWidth := int(float64(m.size.Width) * 0.7)
	secondaryWidth := m.size.Width - mainWidth

	mainScreenStyle := borderStyle.
		Width(mainWidth - h).
		Height(m.size.Height - v)

	if m.game.isWin || m.game.isLose() {
		mainScreenStyle = mainScreenStyle.Foreground(lipgloss.Color("#999"))
	}

	secondaryScreenStyle := borderStyle.
		Width(secondaryWidth - h).
		Height(m.size.Height - v)

	mapContent := m.game.RenderMap()
	menuContent := m.game.RenderSideBar()

	mainView := mainScreenStyle.Render(mapContent)

	var secondaryView string
	if m.game.isWin {
		secondaryView = secondaryScreenStyle.
			Foreground(lipgloss.Color("#00FF00")).
			Render("WIN!!!!")
	} else if m.game.isLose() {
		secondaryView = secondaryScreenStyle.
			Foreground(lipgloss.Color("#FF0000")).
			Render("LOSE!!!!")
	} else {
		secondaryView = secondaryScreenStyle.Render(menuContent)
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, mainView, secondaryView)
}
