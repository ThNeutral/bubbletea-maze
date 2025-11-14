package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var style = lipgloss.NewStyle().
	Border(lipgloss.ASCIIBorder()).
	BorderForeground(lipgloss.Color("240"))

type model struct {
	size Size
	grid *grid
}

func initialModel() model {
	width := 10
	height := 5

	cells := make([]bool, width*height)

	cells[32] = true
	cells[33] = true
	cells[34] = true
	cells[35] = true
	cells[36] = true

	grid := &grid{
		cells: cells,
		width: width,
	}

	return model{
		grid: grid,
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
		}
	case tea.WindowSizeMsg:
		m.size.Height = msg.Height
		m.size.Width = msg.Width
		return m, nil
	}

	return m, nil
}

func (m model) View() string {
	h, v := style.GetFrameSize()

	screenStyle := style.
		Width(m.size.Width - h).
		Height(m.size.Height - v)

	content := m.grid.Render()

	return screenStyle.Render(content)
}
