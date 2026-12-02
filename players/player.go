package players

import (
	"strings"
	"time"
	"uuid"

	"charm.land/ssh"
	gossh "golang.org/x/crypto/ssh"
)

type Player struct {
	Id             uuid.UUID
	Username       string
	Discriminator  string
	RegisteredAt   *time.Time
	DisconnectedAt *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func CanonicalKey(key ssh.PublicKey) string {
	return strings.TrimSuffix(string(gossh.MarshalAuthorizedKey(key)), "\n")
}
