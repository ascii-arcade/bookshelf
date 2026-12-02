package main

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/bubbletea"
	"github.com/ascii-arcade/bookshelf/relay"
	"github.com/ascii-arcade/bookshelf/tui"
)

func ServeSession(player ssh.Session) {
	pty, windows, ok := player.Pty()
	if !ok || player.RawCommand() != "" || player.Subsystem() != "" {
		wish.Fatalln(player, "An interactive SSH terminal is required.")
		return
	}

	input, writer, err := os.Pipe()
	if err != nil {
		wish.Fatalln(player, "Could not open terminal input.")
		return
	}

	pumpDone := make(chan struct{})
	go func() {
		defer close(pumpDone)
		defer writer.Close()
		_, _ = io.Copy(writer, player)
	}()
	defer func() {
		_ = input.Close()
		_ = writer.Close()
		_ = player.Close()
		<-pumpDone
	}()

	model := tui.New(pty.Term, pty.Window.Width, pty.Window.Height, os.Getenv("DEBUG") == "true")
	for {
		options := append(bubbletea.MakeOptions(player), tea.WithInput(input), tea.WithContext(player.Context()))
		program := tea.NewProgram(model, options...)

		resizeContext, stopResize := context.WithCancel(player.Context())
		resizeDone := make(chan struct{})
		go func() {
			defer close(resizeDone)
			for {
				select {
				case <-resizeContext.Done():
					return
				case window, open := <-windows:
					if !open {
						return
					}
					pty.Window = window
					program.Send(tea.WindowSizeMsg{Width: window.Width, Height: window.Height})
				}
			}
		}()

		final, runErr := program.Run()
		stopResize()
		<-resizeDone

		if player.Context().Err() != nil {
			return
		}
		if runErr != nil {
			slog.Error("terminal program failed", "error", runErr, "term", pty.Term, "width", pty.Window.Width, "height", pty.Window.Height)
			wish.Fatalln(player, "Could not start the terminal interface. Check server logs.")
			return
		}

		model = final.(tui.Model)
		if model.SelectedGame == nil {
			return
		}

		game := model.SelectedGame

		_, _ = fmt.Fprintf(player, "Connecting to %s...\r\n", game.Name)
		connection, connectErr := relay.Connect(player.Context(), game, relay.Config{
			KeyDirectory: cmp.Or(os.Getenv("BOOKSHELF_SSH_KEY_PATH"), "/var/lib/bookshelf"),
		}, pty)
		if connectErr != nil {
			slog.Warn("game launch failed", "game", game.Id, "error", connectErr)
			model.SelectedGame = nil
			model.LaunchError = "Could not connect to " + game.Name + ". Check server logs."
			continue
		}

		signals := make(chan ssh.Signal, 128)
		player.Signals(signals)
		defer player.Signals(nil)

		status, relayErr := connection.Run(player.Context(), input, player, player.Stderr(), windows, signals)
		if relayErr != nil {
			slog.Debug("game session ended", "game", game.Id, "error", relayErr)
		}
		_ = player.Exit(status)

		return
	}
}
