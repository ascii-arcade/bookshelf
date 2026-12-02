package main_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"charm.land/ssh"
	main "github.com/ascii-arcade/bookshelf"
	"github.com/ascii-arcade/bookshelf/games"
	"github.com/stretchr/testify/assert"
	gossh "golang.org/x/crypto/ssh"
)

func startTestServer(t *testing.T, signer gossh.Signer, handler ssh.Handler) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	assert.NoError(t, err)

	server := &ssh.Server{Handler: handler, PublicKeyHandler: func(ssh.Context, ssh.PublicKey) bool { return true }}
	server.AddHostKey(signer)

	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = server.Serve(listener)
	}()
	t.Cleanup(func() {
		_ = server.Close()
		<-finished
	})

	return listener.Addr().String()
}

func TestPickerRetriesAndHandsInputToGame(t *testing.T) {
	for _, mode := range []string{"ordinary input", "Ctrl+C byte", "SSH interrupt", "Kitty Ctrl+C"} {
		t.Run(mode, func(t *testing.T) {
			testPickerHandoff(t, mode)
		})
	}
}

func testPickerHandoff(t *testing.T, mode string) {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	assert.NoError(t, err)

	signer, err := gossh.NewSignerFromKey(privateKey)
	assert.NoError(t, err)

	directory := t.TempDir()
	encoded, err := x509.MarshalPKCS8PrivateKey(privateKey)
	assert.NoError(t, err)

	identity := filepath.Join(directory, "id_ed25519")
	err = os.WriteFile(identity, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded}), 0600)
	assert.NoError(t, err)

	t.Setenv("BOOKSHELF_SSH_KEY_PATH", directory)
	backend := startTestServer(t, signer, func(session ssh.Session) {
		pty, _, _ := session.Pty()
		if pty.Term != "xterm-256color" {
			_ = session.Exit(1)
			return
		}
		if mode == "SSH interrupt" {
			signals := make(chan ssh.Signal, 128)
			session.Signals(signals)
			_, _ = io.WriteString(session, "GAME READY\n")
			select {
			case signal := <-signals:
				if signal == ssh.SIGINT {
					_ = session.Exit(130)
				}
			case <-session.Context().Done():
			}
			return
		}
		_, _ = io.WriteString(session, "GAME READY\n")
		if mode == "Ctrl+C byte" || mode == "Kitty Ctrl+C" {
			input := make([]byte, 1)
			if _, err := io.ReadFull(session, input); err == nil && input[0] == 3 {
				_ = session.Exit(130)
			}
			return
		}
		input := make([]byte, 4)
		if _, err := io.ReadFull(session, input); err == nil && string(input) == "ping" {
			_, _ = io.WriteString(session, "pong\n")
			_ = session.Exit(7)
		}
	})

	host, port, _ := net.SplitHostPort(backend)
	portNumber, _ := strconv.Atoi(port)
	original := games.TempGames
	games.TempGames = []*games.Game{{Id: "test", Name: "TEST GAME", Enabled: true, SshHost: host, SshPort: int32(portNumber)}}
	t.Cleanup(func() { games.TempGames = original })

	frontend := startTestServer(t, signer, main.ServeSession)
	client, err := gossh.Dial("tcp", frontend, &gossh.ClientConfig{
		User: "player", Auth: []gossh.AuthMethod{gossh.PublicKeys(signer)},
		HostKeyCallback: gossh.FixedHostKey(signer.PublicKey()), Timeout: 5 * time.Second,
	})
	assert.NoError(t, err)
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stop := context.AfterFunc(ctx, func() { _ = client.Close() })
	defer stop()

	session, err := client.NewSession()
	assert.NoError(t, err)

	defer session.Close()
	input, err := session.StdinPipe()
	assert.NoError(t, err)

	output, err := session.StdoutPipe()
	assert.NoError(t, err)

	terminal := "xterm-256color"
	if mode == "Kitty Ctrl+C" {
		terminal = "xterm-kitty"
	}
	err = session.RequestPty(terminal, 50, 160, gossh.TerminalModes{gossh.ECHO: 0})
	assert.NoError(t, err)

	assert.NoError(t, session.Shell())

	readUntil := func(marker string) {
		t.Helper()
		var received strings.Builder
		buffer := make([]byte, 4096)
		for !strings.Contains(received.String(), marker) {
			count, err := output.Read(buffer)
			received.Write(buffer[:count])
			if err != nil {
				t.Fatalf("waiting for %q: %v; output: %q", marker, err, received.String())
			}
		}
	}

	readUntil("BOOKSHELF")

	_, err = io.WriteString(input, "\r")
	assert.NoError(t, err)

	readUntil("Could not connect to TEST GAME")

	err = os.WriteFile(filepath.Join(directory, "test.pub"), gossh.MarshalAuthorizedKey(signer.PublicKey()), 0600)
	assert.NoError(t, err)

	_, err = io.WriteString(input, "\r")
	assert.NoError(t, err)

	readUntil("GAME READY")

	if mode == "SSH interrupt" {
		err := session.Signal(gossh.SIGINT)
		assert.NoError(t, err)
	} else {
		message := "ping"
		if mode == "Ctrl+C byte" || mode == "Kitty Ctrl+C" {
			message = "\x03"
		}
		_, err := io.WriteString(input, message)
		assert.NoError(t, err)
	}

	remaining, err := io.ReadAll(output)
	assert.NoError(t, err)
	if mode == "ordinary input" && !strings.Contains(string(remaining), "pong") {
		t.Fatalf("game input/output failed: %q, %v", remaining, err)
	}

	expectedStatus := 130
	if mode == "ordinary input" {
		expectedStatus = 7
	}

	exitError, ok := session.Wait().(*gossh.ExitError)
	if !ok || exitError.ExitStatus() != expectedStatus {
		t.Fatalf("expected forwarded game exit status %d, got %v", expectedStatus, exitError)
	}
}
