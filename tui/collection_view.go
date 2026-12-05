package tui

import (
	"strings"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/ascii-arcade/bookshelf/games"
)

func (m Model) collectionBody(width, height int) string {
	shelf := m.gameList(width, m.availableGames)
	info := m.gameInfo(width)
	fillerHeight := max(0, height-lipgloss.Height(shelf)-lipgloss.Height(info)-1)

	return lipgloss.JoinVertical(
		lipgloss.Center,
		shelf,
		"",
		info,
		m.txtStyle.Height(fillerHeight).Width(width).Render(""),
	)
}

func (m Model) collectionControls() []string {
	return []string{"left/right or h/l: select", "enter: play"}
}

func (m Model) gameList(width int, gameList []*games.Game) string {
	const (
		gamesPerShelf = 4
		cardWidth     = 18
		cardHeight    = 5
		cardGap       = 2
	)

	shelfWidth := width - 20
	var shelves []string

	for start := 0; start < len(gameList); start += gamesPerShelf {
		end := min(start+gamesPerShelf, len(gameList))
		rowParts := make([]string, 0, (end-start)*2-1)
		for index, game := range gameList[start:end] {
			if index > 0 {
				rowParts = append(rowParts, strings.Repeat(" ", cardGap))
			}
			name := game.Name
			if m.cursor == start+index {
				name = "> " + name + " <"
			}
			rowParts = append(rowParts, m.txtStyle.
				Border(lipgloss.NormalBorder()).
				Width(cardWidth).
				Height(cardHeight).
				Align(lipgloss.Center, lipgloss.Center).
				Render(name))
		}

		row := lipgloss.JoinHorizontal(lipgloss.Top, rowParts...)
		shelves = append(shelves, lipgloss.PlaceHorizontal(width, lipgloss.Center, row))

		if end <= len(gameList) {
			divider := strings.Repeat("=", shelfWidth)
			shelves = append(shelves, lipgloss.PlaceHorizontal(width, lipgloss.Center, divider))
		}
	}

	return strings.Join(shelves, "\n")
}

func (m Model) gameInfo(width int) string {
	innerWidth := width - 20

	frame := m.txtStyle.
		Border(lipgloss.NormalBorder()).
		Width(innerWidth).
		Align(lipgloss.Center, lipgloss.Center)

	if m.debug {
		frame = frame.Border(lipgloss.ASCIIBorder()).BorderForeground(lipgloss.Red)
	}

	content := frame.Render("No games available")
	if len(m.availableGames) > 0 {
		content = m.availableGames[m.cursor].Render(frame)
	}

	return lipgloss.PlaceHorizontal(width, lipgloss.Center, content)
}
