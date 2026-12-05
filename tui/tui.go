// Package tui manages the bookshelf interfaces
package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/ascii-arcade/bookshelf/games"
	"github.com/ascii-arcade/bookshelf/players"
)

type Model struct {
	term    string
	session string

	txtStyle lipgloss.Style
	width    int
	height   int

	currentScreen  screen
	cursor         int
	availableGames []*games.Game
	SelectedGame   *games.Game
	LaunchError    string

	player *players.Player

	debug bool
}

func New(term string, width, height int, player *players.Player, debug bool) Model {
	return Model{
		term:     term,
		txtStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("10")),
		width:    width,
		height:   height,
		cursor:   0,
		availableGames: slices.DeleteFunc(slices.Clone(games.TempGames), func(game *games.Game) bool {
			return game == nil || !game.Enabled
		}),
		player: player,
		debug:  debug,
	}
}

func (m Model) Init() tea.Cmd {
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
		case "c":
			m.currentScreen = screenCollection
		case "p":
			m.currentScreen = screenProfile
		case "f":
			m.currentScreen = screenFriends
		case "ctrl+c", "q":
			return m, tea.Quit
		case "left", "h":
			if m.currentScreen == screenCollection && m.cursor > 0 {
				m.cursor--
			}
		case "right", "l":
			if m.currentScreen == screenCollection && m.cursor+1 < len(m.availableGames) {
				m.cursor++
			}
		case "enter":
			if m.currentScreen == screenCollection && len(m.availableGames) > 0 {
				m.SelectedGame = m.availableGames[m.cursor]
				return m, tea.Quit
			}
		case "esc":
			if m.currentScreen != screenCollection {
				m.currentScreen = screenCollection
			}
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	if m.width < 150 {
		return tea.NewView("Window too narrow")
	}

	if m.height < 45 {
		return tea.NewView("Window too short")
	}

	view := tea.NewView(m.layout())
	view.AltScreen = true
	return view
}

func (m Model) layout() string {
	width := min(m.width, 175)
	height := min(m.height, 50)

	full := lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		Align(lipgloss.Center, lipgloss.Center)
	if m.debug {
		full = full.
			Border(lipgloss.ASCIIBorder()).
			BorderForeground(lipgloss.Red)
	}

	frame := m.txtStyle.
		Border(lipgloss.NormalBorder()).
		Align(lipgloss.Center).
		Padding(0, 1)
	frameWidth, frameHeight := frame.GetFrameSize()
	contentWidth := width - frameWidth
	contentHeight := height - frameHeight

	header := m.header(contentWidth)
	footer := m.footer(contentWidth)
	bodyHeight := max(0, contentHeight-lipgloss.Height(header)-lipgloss.Height(footer)-2)
	body := lipgloss.NewStyle().
		Width(contentWidth).
		Height(bodyHeight).
		Render(m.screenBody(contentWidth, bodyHeight))

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		header,
		"",
		body,
		"",
		footer,
	)

	return full.Render(
		frame.
			Width(width).
			Height(height).
			Render(content),
	)
}

func (m Model) screenBody(width, height int) string {
	switch m.currentScreen {
	case screenCollection:
		return m.collectionBody(width, height)
	case screenProfile:
		return m.profileBody()
	case screenFriends:
		return m.friendsBody()
	default:
		return ""
	}
}

func (m Model) header(width int) string {
	leftWidth := width / 2
	rightWidth := width - leftWidth

	left := m.txtStyle.Width(leftWidth).Render(m.menu())

	right := m.txtStyle.
		Width(rightWidth).
		Align(lipgloss.Right).
		Render(fmt.Sprintf("%s#%s", m.player.Username, m.player.Discriminator))

	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

func (m Model) footer(width int) string {
	content := strings.Join(append(m.screenControls(), m.commonControls()...), "   ")
	return m.txtStyle.Width(width).Align(lipgloss.Center).Render(content)
}

func (m Model) screenControls() []string {
	switch m.currentScreen {
	case screenCollection:
		return m.collectionControls()
	case screenProfile:
		return m.profileControls()
	case screenFriends:
		return m.friendsControls()
	default:
		return []string{}
	}
}

func (m Model) commonControls() []string {
	common := []string{"c: collection", "p: profile", "f: friends", "q: quit"}
	for i := range common {
		if i == int(m.currentScreen) {
			common = slices.Delete(common, i, i+1)
			break
		}
	}
	return common
}

func (m Model) menu() string {
	menuItems := []string{"Collection", "Profile", "Friends"}
	var menu strings.Builder
	for i, item := range menuItems {
		if i == int(m.currentScreen) {
			menu.WriteString("[ ")
			menu.WriteString(item)
			menu.WriteString(" ]")
		} else {
			menu.WriteString(item)
		}
		if i < len(menuItems)-1 {
			menu.WriteString("   ")
		}
	}
	return menu.String()
}
