// Package tui manages the bookshelf interfaces
package tui

import (
	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/ascii-arcade/bookshelf/games"
	"slices"
)

type Model struct {
	term     string
	txtStyle lipgloss.Style
	width    int
	height   int

	activeScreen   screen
	cursor         int
	availableGames []*games.Game
	SelectedGame   *games.Game
	LaunchError    string

	debug bool
}

func New(term string, width, height int, debug bool) Model {
	return Model{
		term:         term,
		txtStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("10")),
		width:        width,
		height:       height,
		activeScreen: screenShelf,
		cursor:       0,
		availableGames: slices.DeleteFunc(slices.Clone(games.TempGames), func(game *games.Game) bool {
			return game == nil || !game.Enabled
		}),
		debug: debug,
	}
}

func (m Model) Init() tea.Cmd {
	m.activeScreen = screenShelf
	return tea.Batch(
		tea.RequestBackgroundColor,
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "left", "h":
			if m.cursor > 0 {
				m.cursor--
			}
		case "right", "l":
			if m.cursor+1 < len(m.availableGames) {
				m.cursor++
			}
		case "enter":
			if len(m.availableGames) > 0 {
				m.SelectedGame = m.availableGames[m.cursor]
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	var view tea.View

	if m.width < 150 {
		return tea.NewView("Window too narrow")
	}

	if m.height < 45 {
		return tea.NewView("Window too short")
	}

	switch m.activeScreen {
	case screenShelf:
		view = m.ShelfView()
	}

	view.AltScreen = true
	return view
}
