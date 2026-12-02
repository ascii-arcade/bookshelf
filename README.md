# Bookshelf
The way to browse and connect to ascii-arcade games

## Deploying with systemd

The systemd unit is maintained in `deploy/systemd/bookshelf.service` in this
repository.

Download the unit and a published release, then verify the
binary's checksum. This defaults to the latest published release; set `VERSION`
to a release tag beforehand to select another version.

```sh
VERSION="${VERSION:-latest}"
if [ "$VERSION" = latest ]; then
	RELEASE_URL=$(curl -fsSL -o /dev/null -w '%{url_effective}' https://github.com/ascii-arcade/bookshelf/releases/latest)
	VERSION="${RELEASE_URL##*/}"
fi
BASE_URL="https://github.com/ascii-arcade/bookshelf/releases/download/$VERSION"
curl -fL "https://raw.githubusercontent.com/ascii-arcade/bookshelf/$VERSION/deploy/systemd/bookshelf.service" -o /tmp/bookshelf.service
curl -fLO "$BASE_URL/bookshelf-linux-amd64"
curl -fLO "$BASE_URL/bookshelf-linux-amd64.sha256"
sha256sum -c bookshelf-linux-amd64.sha256
```

Create the environment file before starting the service:

```sh
sudo mkdir -p /etc/bookshelf
sudo vim /etc/bookshelf/configs.env
sudo chmod 0600 /etc/bookshelf/configs.env
```

For example, to listen on all IPv4 interfaces on port 2323:

```ini
BOOKSHELF_HOST=0.0.0.0
BOOKSHELF_PORT=2323
```

Then install the binary and unit and start the service:

```sh
sudo useradd --system --user-group --no-create-home --shell /usr/sbin/nologin bookshelf
sudo install -m 0755 bookshelf-linux-amd64 /usr/local/bin/bookshelf
sudo install -m 0644 /tmp/bookshelf.service /etc/systemd/system/bookshelf.service
sudo systemctl daemon-reload
sudo systemctl enable --now bookshelf.service
```

The service stores its SSH host key in `/var/lib/bookshelf/id_ed25519`.
Keep this directory across upgrades and back up the private key securely to
avoid changing the server's SSH identity. View logs with
`sudo journalctl -u bookshelf.service -f`.

## Game SSH relay

Enter on the shelf closes the picker and connects to the selected game's SSH
server. Failed connections reopen the shelf with the same selection and an
error. After a successful launch, game exit closes the player's SSH session.
No database connection or player identity handoff is needed for this prototype.

Bookshelf reads each game's **SSH host public key** from `/var/lib/bookshelf/<game-id>.pub`,
for example `/var/lib/bookshelf/farkle.pub`. Use the OpenSSH public-key file belonging to
the game's SSH server. A different key causes the connection to be rejected.
Files are read on each launch, so replacing a pin does not require a restart.

Bookshelf reuses its **private SSH host key**, `id_ed25519`, to authenticate to
games. Startup creates it if missing. It lives alongside the game host public
keys in one directory, defaulting to `/var/lib/bookshelf`:

```text
/var/lib/bookshelf/
	id_ed25519
	id_ed25519.pub
	farkle.pub
	flip7.pub
	knucklebones.pub
```

Configure each game server to trust Bookshelf's `id_ed25519.pub` for the SSH
username `bookshelf`. Keep the private key on Bookshelf only with permissions
`0600`. The files must be readable by the user running Bookshelf. To override
the shared directory for both startup and the relay, set:

```ini
BOOKSHELF_SSH_KEY_PATH=/var/lib/bookshelf
```
