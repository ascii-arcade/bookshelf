package tui

import (
	"fmt"
	"strings"
	"testing"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/ascii-arcade/bookshelf/players"
	"github.com/charmbracelet/x/ansi"
)

func TestLayoutHeaderAlignment(t *testing.T) {
	for _, width := range []int{150, 175} {
		for _, currentScreen := range []screen{screenCollection, screenProfile, screenFriends} {
			t.Run(fmt.Sprintf("width=%d/screen=%d", width, currentScreen), func(t *testing.T) {
				player := &players.Player{Username: "testplayer", Discriminator: "1234"}
				m := New("", width, 45, player, false)
				m.currentScreen = currentScreen
				lines := strings.Split(ansi.Strip(m.layout()), "\n")
				header := lines[1]
				menu := m.menu()
				username := player.Username + "#" + player.Discriminator

				menuStart := strings.Index(header, menu)
				usernameStart := strings.Index(header, username)
				if menuStart < 0 || usernameStart < 0 {
					t.Fatalf("menu and username must share the header row: %q", header)
				}
				if got := lipgloss.Width(header[:menuStart]); got != 2 {
					t.Errorf("menu must follow the left border and padding; got %d columns", got)
				}
				if got := lipgloss.Width(header[usernameStart+len(username):]); got != 2 {
					t.Errorf("username must precede the right padding and border; got %d columns", got)
				}
			})
		}
	}
}
