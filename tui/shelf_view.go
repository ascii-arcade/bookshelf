package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/ascii-arcade/bookshelf/games"
)

func (m Model) ShelfView() tea.View {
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

	frameWidth, _ := frame.GetFrameSize()
	contentWidth := width - frameWidth

	header := m.headerView(contentWidth)
	collection := m.collectionView(contentWidth)
	gameInfo := m.gameInfo(contentWidth)
	headerHeight := lipgloss.Height(header)
	collectionHeight := lipgloss.Height(collection)
	gameInfoHeight := lipgloss.Height(gameInfo)
	fillerHeight := height - (headerHeight + collectionHeight + gameInfoHeight)

	footer := m.footer(contentWidth)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		header,
		"",
		collection,
		"",
		gameInfo,
		"",
		m.txtStyle.Height(fillerHeight).Width(contentWidth).Render(""),
		"",
		footer,
	)

	return tea.NewView(
		full.Render(
			frame.
				Width(width).
				Height(height).
				Render(content),
		),
	)
}

func (m Model) headerView(width int) string {
	leftWidth := width / 2
	rightWidth := width - leftWidth

	left := m.txtStyle.Width(leftWidth).Render("BOOKSHELF\nBrowse the collection")
	if m.LaunchError != "" {
		left = m.txtStyle.Width(leftWidth).Render("BOOKSHELF\n" + m.LaunchError)
	}

	right := m.txtStyle.Width(rightWidth).Align(lipgloss.Right).Render("User#0000\nCONNECTED")

	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

func (m Model) collectionView(width int) string {
	innerWidth := width - 20
	leftWidth := innerWidth / 2
	rightWidth := innerWidth - leftWidth

	left := m.txtStyle.Width(leftWidth).Render("COLLECTION")
	right := m.txtStyle.Width(rightWidth).Align(lipgloss.Right).Render("SHELF 1 of 1")

	heading := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	heading = lipgloss.PlaceHorizontal(width, lipgloss.Center, heading)

	content := lipgloss.JoinVertical(
		lipgloss.Top,
		heading,
		m.gameShelf(width, m.availableGames),
	)

	return lipgloss.PlaceHorizontal(
		width,
		lipgloss.Center,
		content,
	)
}

func (m Model) gameShelf(width int, gameList []*games.Game) string {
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

func (m Model) footer(width int) string {
	content := m.txtStyle.Width(width).Align(lipgloss.Center).Render("Press 'q' to quit")
	return lipgloss.PlaceHorizontal(width, lipgloss.Center, content)
}
