package games

import lipgloss "charm.land/lipgloss/v2"

type Game struct {
	Id          string
	Name        string
	Description string
	Enabled     bool
	SshHost     string
	SshPort     int32
	SshHostKey  string
}

var TempGames = []*Game{
	{
		Id:      "farkle",
		Enabled: true,
		Name:    "FARKLE",
		Description: `Fast-paced, push-your-luck dice game for two or more players 
		using six six-sided dice, where players roll to build combinations and race 
		to reach 10,000 points`,
		SshHost: "ascii-arcade.games",
		SshPort: 2022,
	},
	{
		Id:      "turnseven",
		Enabled: true,
		Name:    "TURN SEVEN",
		Description: `Fast-paced card game where players flip cards, avoiding matches, 
		trying to get to a score of 200`,
		SshHost: "ascii-arcade.games",
		SshPort: 2024,
	},
	{
		Id:          "knucklebones",
		Name:        "KNUCKLEBONES",
		Description: `A dice game of risk and reward`,
		SshHost:     "ascii-arcade.games",
		SshPort:     2023,
		Enabled:     false,
	},
}

func (g *Game) Render(style lipgloss.Style) string {
	return style.Render(g.Name + "\n" + g.Description)
}
