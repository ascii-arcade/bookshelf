package relay_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"charm.land/ssh"
	"github.com/ascii-arcade/bookshelf/games"
	"github.com/ascii-arcade/bookshelf/relay"
	"github.com/stretchr/testify/assert"
	gossh "golang.org/x/crypto/ssh"
)

func testSigner(t *testing.T) (gossh.Signer, []byte) {
	t.Helper()

	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	signer, err := gossh.NewSignerFromKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}

	return signer, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded})
}

func testGame(t *testing.T, handler ssh.Handler) (*games.Game, relay.Config) {
	t.Helper()

	hostSigner, _ := testSigner(t)
	serviceSigner, identity := testSigner(t)
	directory := t.TempDir()

	config := relay.Config{KeyDirectory: directory}
	err := os.WriteFile(filepath.Join(directory, "id_ed25519"), identity, 0600)
	assert.NoError(t, err)

	err = os.WriteFile(filepath.Join(directory, "test.pub"), gossh.MarshalAuthorizedKey(hostSigner.PublicKey()), 0600)
	assert.NoError(t, err)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	assert.NoError(t, err)

	server := &ssh.Server{
		Handler: handler,
		PublicKeyHandler: func(ctx ssh.Context, key ssh.PublicKey) bool {
			return ctx.User() == "bookshelf" && ssh.KeysEqual(key, serviceSigner.PublicKey())
		},
	}
	server.AddHostKey(hostSigner)

	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = server.Serve(listener)
	}()
	t.Cleanup(func() {
		_ = server.Close()
		<-finished
	})

	host, port, _ := net.SplitHostPort(listener.Addr().String())
	portNumber, _ := strconv.Atoi(port)
	return &games.Game{Id: "test", SshHost: host, SshPort: int32(portNumber)}, config
}

func TestRelayTerminalAndExitStatus(t *testing.T) {
	observed := make(chan string, 1)
	ready := make(chan struct{})

	game, config := testGame(t, func(session ssh.Session) {
		pty, windows, _ := session.Pty()
		close(ready)
		window := <-windows
		for window.Width != 100 || window.Height != 35 {
			select {
			case window = <-windows:
			case <-session.Context().Done():
				return
			}
		}
		input := make([]byte, 5)
		_, err := io.ReadFull(session, input)
		observed <- fmt.Sprintf("%s %dx%d %d %s %v", pty.Term, pty.Window.Width, pty.Window.Height, pty.Modes[gossh.ECHO], input, err)
		_, _ = io.WriteString(session, "game output")
		_, _ = io.WriteString(session.Stderr(), "game stderr")
		_ = session.Exit(7)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	connection, err := relay.Connect(ctx, game, config, ssh.Pty{
		Term: "xterm-256color", Window: ssh.Window{Width: 160, Height: 50},
		Modes: gossh.TerminalModes{gossh.ECHO: 0},
	})
	assert.NoError(t, err)

	select {
	case <-ready:
	case <-ctx.Done():
		t.Fatal("game handler did not start")
	}
	windows := make(chan ssh.Window, 1)
	windows <- ssh.Window{Width: 100, Height: 35}
	var output, stderr bytes.Buffer
	status, err := connection.Run(ctx, io.NopCloser(strings.NewReader("hello")), &output, &stderr, windows, nil)
	assert.Equal(t, 7, status)
	assert.Error(t, err)
	assert.Equal(t, "game output", output.String())
	assert.Equal(t, "game stderr", stderr.String())
	assert.Equal(t, "game output", output.String())
	assert.Equal(t, "game stderr", stderr.String())
	assert.Equal(t, "xterm-256color 160x50 0 hello <nil>", <-observed)
}

func TestGameTerminalCompatibility(t *testing.T) {
	for _, terminal := range []string{"xterm-kitty", "xterm-256color", "screen-256color", "linux"} {
		t.Run(terminal, func(t *testing.T) {
			received := make(chan string, 1)

			game, config := testGame(t, func(session ssh.Session) {
				pty, _, _ := session.Pty()
				received <- pty.Term
				_ = session.Exit(0)
			})
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			connection, err := relay.Connect(ctx, game, config, ssh.Pty{
				Term: terminal, Window: ssh.Window{Width: 80, Height: 24},
			})
			assert.NoError(t, err)

			status, err := connection.Run(ctx, io.NopCloser(strings.NewReader("")), io.Discard, io.Discard, nil, nil)
			assert.NoError(t, err)
			assert.Equal(t, 0, status)

			expected := terminal
			if terminal == "xterm-kitty" {
				expected = "xterm-256color"
			}
			assert.Equal(t, expected, <-received)
		})
	}
}

func TestRejectMismatchedHostKey(t *testing.T) {
	game, config := testGame(t, func(ssh.Session) {})
	wrongSigner, _ := testSigner(t)

	err := os.WriteFile(filepath.Join(config.KeyDirectory, "test.pub"), gossh.MarshalAuthorizedKey(wrongSigner.PublicKey()), 0600)
	assert.NoError(t, err)

	connection, err := relay.Connect(context.Background(), game, config, ssh.Pty{})
	assert.Error(t, err)
	assert.Nil(t, connection)
	assert.Contains(t, err.Error(), "host key mismatch")
}

func TestCancellationClosesGameAndInput(t *testing.T) {
	disconnected := make(chan struct{})

	game, config := testGame(t, func(session ssh.Session) {
		<-session.Context().Done()
		close(disconnected)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	connection, err := relay.Connect(ctx, game, config, ssh.Pty{Term: "xterm", Window: ssh.Window{Width: 80, Height: 24}})
	assert.NoError(t, err)

	input, writer := io.Pipe()
	defer writer.Close()

	result := make(chan int, 1)
	go func() {
		status, _ := connection.Run(ctx, input, io.Discard, io.Discard, nil, nil)
		result <- status
	}()
	cancel()

	select {
	case status := <-result:
		assert.NotEqual(t, 0, status, "expected non-zero status for canceled session")
	case <-time.After(5 * time.Second):
		t.Fatal("relay did not stop after cancellation")
	}
	select {
	case <-disconnected:
	case <-time.After(5 * time.Second):
		t.Fatal("game connection remained open")
	}
}

func TestRejectInvalidGameID(t *testing.T) {
	_, err := relay.Connect(context.Background(), &games.Game{Id: "../outside"}, relay.Config{}, ssh.Pty{})
	assert.Error(t, err)
	assert.Equal(t, "invalid game ID", err.Error())
}

func TestCtrlCReachesGame(t *testing.T) {
	for _, mode := range []string{"input byte", "SSH signal"} {
		t.Run(mode, func(t *testing.T) {
			received := make(chan bool, 1)

			game, config := testGame(t, func(session ssh.Session) {
				if mode == "input byte" {
					input := make([]byte, 1)
					_, err := io.ReadFull(session, input)
					received <- err == nil && input[0] == 3
				} else {
					signals := make(chan ssh.Signal, 128)
					session.Signals(signals)
					select {
					case signal := <-signals:
						received <- signal == ssh.SIGINT
					case <-session.Context().Done():
						return
					}
				}
				_ = session.Exit(130)
			})

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			connection, err := relay.Connect(ctx, game, config, ssh.Pty{Term: "xterm", Window: ssh.Window{Width: 80, Height: 24}})
			assert.NoError(t, err)

			signals := make(chan ssh.Signal, 1)
			input := "\x03"
			if mode == "SSH signal" {
				input = ""
				signals <- ssh.SIGINT
			}

			windows := make(chan ssh.Window)
			close(windows)

			status, err := connection.Run(ctx, io.NopCloser(strings.NewReader(input)), io.Discard, io.Discard, windows, signals)
			assert.Equal(t, 130, status, "expected interrupted exit 130")

			select {
			case correct := <-received:
				assert.True(t, correct, "game did not receive Ctrl+C unchanged")
			default:
				assert.Fail(t, "game did not observe interrupt")
			}
		})
	}
}
