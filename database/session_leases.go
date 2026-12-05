package database

type AuthMode string

const (
	AuthModeSSHKey   AuthMode = "ssh_key"
	AuthModeRecovery AuthMode = "recovery"
	AuthModeGuest    AuthMode = "guest"
)

func (a AuthMode) String() string {
	return string(a)
}
