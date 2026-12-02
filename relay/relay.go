package relay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"charm.land/ssh"
	"github.com/ascii-arcade/bookshelf/games"
	"github.com/muesli/cancelreader"
	gossh "golang.org/x/crypto/ssh"
)

type Config struct {
	KeyDirectory string
}

type Connection struct {
	client  *gossh.Client
	session *gossh.Session
	stdin   io.WriteCloser
	stdout  io.Reader
	stderr  io.Reader
}

func Connect(ctx context.Context, game *games.Game, config Config, pty ssh.Pty) (_ *Connection, err error) {
	if game.Id == "" || strings.ContainsAny(game.Id, `/\`) || game.Id == "." || game.Id == ".." {
		return nil, errors.New("invalid game ID")
	}

	publicKey, err := os.ReadFile(filepath.Join(config.KeyDirectory, game.Id+".pub"))
	if err != nil {
		return nil, fmt.Errorf("read game host key: %w", err)
	}

	hostKey, _, _, _, err := gossh.ParseAuthorizedKey(publicKey)
	if err != nil {
		return nil, fmt.Errorf("parse game host key: %w", err)
	}

	privateKey, err := os.ReadFile(filepath.Join(config.KeyDirectory, "id_ed25519"))
	if err != nil {
		return nil, fmt.Errorf("read service identity: %w", err)
	}

	signer, err := gossh.ParsePrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("parse service identity: %w", err)
	}

	address := net.JoinHostPort(game.SshHost, strconv.Itoa(int(game.SshPort)))
	setupContext, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	socket, err := (&net.Dialer{}).DialContext(setupContext, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("dial game: %w", err)
	}
	stopCancellation := context.AfterFunc(setupContext, func() { _ = socket.Close() })
	defer stopCancellation()

	deadline, _ := setupContext.Deadline()
	if err := socket.SetDeadline(deadline); err != nil {
		_ = socket.Close()
		return nil, err
	}

	transport, channels, requests, err := gossh.NewClientConn(socket, address, &gossh.ClientConfig{
		User:            "bookshelf",
		Auth:            []gossh.AuthMethod{gossh.PublicKeys(signer)},
		HostKeyCallback: gossh.FixedHostKey(hostKey),
	})
	if err != nil {
		_ = socket.Close()
		return nil, fmt.Errorf("game SSH handshake: %w", err)
	}

	connection := &Connection{client: gossh.NewClient(transport, channels, requests)}
	defer func() {
		if err != nil {
			_ = connection.client.Close()
		}
	}()

	connection.session, err = connection.client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("open game session: %w", err)
	}

	connection.stdin, err = connection.session.StdinPipe()
	if err != nil {
		return nil, err
	}

	connection.stdout, err = connection.session.StdoutPipe()
	if err != nil {
		return nil, err
	}

	connection.stderr, err = connection.session.StderrPipe()
	if err != nil {
		return nil, err
	}

	if pty.Term == "xterm-kitty" {
		pty.Term = "xterm-256color"
	}
	if err = connection.session.RequestPty(pty.Term, pty.Window.Height, pty.Window.Width, pty.Modes); err != nil {
		return nil, fmt.Errorf("request game terminal: %w", err)
	}

	if err = connection.session.Shell(); err != nil {
		return nil, fmt.Errorf("start game: %w", err)
	}

	if err = socket.SetDeadline(time.Time{}); err != nil {
		return nil, err
	}

	return connection, nil
}

func (connection *Connection) Run(ctx context.Context, input io.ReadCloser, output, stderr io.Writer, windows <-chan ssh.Window, signals <-chan ssh.Signal) (int, error) {
	defer connection.client.Close()
	defer input.Close()

	reader, err := cancelreader.NewReader(input)
	if err != nil {
		return 1, err
	}
	defer reader.Close()

	stopInput := sync.OnceFunc(func() {
		reader.Cancel()
		if _, isFile := input.(cancelreader.File); !isFile {
			_ = input.Close()
		}
	})

	cancellationDone := make(chan struct{})
	stopCancellation := context.AfterFunc(ctx, func() {
		defer close(cancellationDone)
		_ = connection.client.Close()
		stopInput()
	})
	defer func() {
		if !stopCancellation() {
			<-cancellationDone
		}
	}()

	var wg sync.WaitGroup
	wg.Go(func() {
		_, _ = io.Copy(connection.stdin, reader)
		_ = connection.stdin.Close()
	})
	wg.Go(func() {
		if _, err := io.Copy(output, connection.stdout); err != nil {
			_ = connection.client.Close()
		}
	})
	wg.Go(func() {
		if _, err := io.Copy(stderr, connection.stderr); err != nil {
			_ = connection.client.Close()
		}
	})

	resizeContext, cancel := context.WithCancel(ctx)
	resizeDone := make(chan struct{})
	go func() {
		defer close(resizeDone)
		for {
			select {
			case <-resizeContext.Done():
				return
			case signal, ok := <-signals:
				if !ok {
					signals = nil
					continue
				}
				if err := connection.session.Signal(gossh.Signal(signal)); err != nil {
					_ = connection.client.Close()
					return
				}
			case window, ok := <-windows:
				if !ok {
					windows = nil
					continue
				}
				if err := connection.session.WindowChange(window.Height, window.Width); err != nil {
					_ = connection.client.Close()
					return
				}
			}
		}
	}()

	err = connection.session.Wait()
	cancel()

	_ = connection.client.Close()
	stopInput()
	<-resizeDone

	wg.Wait()
	if err == nil {
		return 0, nil
	}

	if exitError, ok := errors.AsType[*gossh.ExitError](err); ok {
		return exitError.ExitStatus(), err
	}

	return 1, err
}
