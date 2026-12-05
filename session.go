package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"
	"uuid"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	wish "charm.land/wish/v2"
	"charm.land/wish/v2/bubbletea"
	"github.com/ascii-arcade/bookshelf/database"
	"github.com/ascii-arcade/bookshelf/relay"
	"github.com/ascii-arcade/bookshelf/tui"
	"github.com/ascii-arcade/bookshelf/utilities"
	"github.com/jackc/pgx/v5"
)

func ServeSession(sess ssh.Session) {
	pty, windows, ok := sess.Pty()
	if !ok || sess.RawCommand() != "" || sess.Subsystem() != "" {
		wish.Fatalln(sess, "An interactive SSH terminal is required.")
		return
	}

	input, writer, err := os.Pipe()
	if err != nil {
		wish.Fatalln(sess, "Could not open terminal input.")
		return
	}

	pumpDone := make(chan struct{})
	go func() {
		defer close(pumpDone)
		defer writer.Close()
		_, _ = io.Copy(writer, sess)
	}()
	defer func() {
		_ = input.Close()
		_ = writer.Close()
		_ = sess.Close()
		<-pumpDone
	}()

	ctx := sess.Context()

	db, err := database.Get(ctx)
	if err != nil {
		wish.Fatalln(sess, "Could not connect to the database.")
		return
	}

	if !db.Ping() {
		wish.Fatalln(sess, "Database ping failed.")
		return
	}

	player, err := db.GetPlayerBySshKey(ctx, sess.PublicKey())
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		wish.Fatalln(sess, "Could not find player associated with this SSH key.")
		return
	}

	if player == nil {
		// create a new player if none exists for this SSH key
		player, err = db.CreatePlayer(ctx, utilities.GenerateRandomName())
		if err != nil {
			wish.Fatalln(sess, "Could not create player for this SSH key.")
			return
		}
		if err := db.CreatePlayerKey(ctx, player.Id, sess.PublicKey(), "default"); err != nil {
			wish.Fatalln(sess, "Could not create player key for this SSH key.")
			return
		}
	}

	sessionId, err := db.AcquireSessionLease(ctx, player.Id, database.AuthModeSSHKey)
	if err != nil {
		wish.Fatalln(sess, "Could not create player session lease for this SSH key.")
		return
	}

	go func(pid, sid uuid.UUID) {
		ticker := time.NewTicker(time.Second * 10)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := db.RenewPlayerSessionLease(ctx, pid, sid); err != nil {
					slog.Warn("failed to renew player session lease", "error", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}(player.Id, sessionId)

	model := tui.New(
		pty.Term,
		pty.Window.Width,
		pty.Window.Height,
		player,
		os.Getenv("DEBUG") == "true",
	)
	for {
		options := append(bubbletea.MakeOptions(sess), tea.WithInput(input), tea.WithContext(ctx))
		program := tea.NewProgram(model, options...)

		resizeContext, stopResize := context.WithCancel(ctx)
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

		if ctx.Err() != nil {
			return
		}
		if runErr != nil {
			slog.Error("terminal program failed", "error", runErr, "term", pty.Term, "width", pty.Window.Width, "height", pty.Window.Height)
			wish.Fatalln(sess, "Could not start the terminal interface. Check server logs.")
			return
		}

		model = final.(tui.Model)
		if model.SelectedGame == nil {
			return
		}

		game := model.SelectedGame

		_, _ = fmt.Fprintf(sess, "Connecting to %s...\r\n", game.Name)
		connection, connectErr := relay.Connect(ctx, game, relay.Config{
			KeyDirectory: cmp.Or(os.Getenv("BOOKSHELF_SSH_KEY_PATH"), "/var/lib/bookshelf"),
		}, pty)
		if connectErr != nil {
			slog.Warn("game launch failed", "game", game.Id, "error", connectErr)
			model.SelectedGame = nil
			model.LaunchError = "Could not connect to " + game.Name + ". Check server logs."
			continue
		}

		signals := make(chan ssh.Signal, 128)
		sess.Signals(signals)
		defer sess.Signals(nil)

		status, relayErr := connection.Run(ctx, input, sess, sess.Stderr(), windows, signals)
		if relayErr != nil {
			slog.Debug("game session ended", "game", game.Id, "error", relayErr)
		}
		_ = sess.Exit(status)

		return
	}
}
