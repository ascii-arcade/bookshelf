package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"
	"github.com/ascii-arcade/bookshelf/tui"
)

const (
	Version = "development" // replace on build with "-X 'main.Version={version}'"
)

func main() {
	// set slog to debug level
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})))

	ctx := context.Background()
	// db, err := database.Get(ctx)
	// if err != nil {
	// 	panic(err)
	// }

	// if !db.Ping() {
	// 	slog.Error("database ping failed")
	// 	os.Exit(1)
	// }

	slog.Debug("database connected")

	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(os.Getenv("BOOKSHELF_HOST"), os.Getenv("BOOKSHELF_PORT"))),
		wish.WithPublicKeyAuth(func(ctx ssh.Context, key ssh.PublicKey) bool {
			// if key.Type() != "ssh-rsa" {
			// 	return false
			// }

			// db, err := database.Get(ctx)
			// if err != nil {
			// 	return false
			// }

			// active, revoked, err := db.ValidKey(ctx, key)
			// if err != nil {
			// 	return false
			// }
			// if !active || revoked {
			// 	return false
			// }

			return true
		}),
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler),
			activeterm.Middleware(),
			logging.Middleware(),
		),
	)
	if err != nil {
		panic(err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt)
	go func() {
		slog.Info("starting ssh server")

		if err := s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			slog.Error("could not start server", "error", err)
			done <- nil
		}

		slog.Info("ssh server stopped")
	}()

	<-done
	slog.Info("stopping ssh server")
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		slog.Error("could not stop server", "error", err)
	}
}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := s.Pty()
	m := tui.New(pty.Term, pty.Window.Width, pty.Window.Height, os.Getenv("DEBUG") == "true")

	return m, []tea.ProgramOption{}
}
