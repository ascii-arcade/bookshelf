package database

import (
	"context"
	"uuid"

	"charm.land/ssh"
	"github.com/ascii-arcade/bookshelf/database/internal/queries"
	"github.com/ascii-arcade/bookshelf/players"
	"github.com/jackc/pgx/v5/pgtype"
)

func (db *Database) ValidKey(ctx context.Context, key ssh.PublicKey) (bool, bool, error) {
	status, err := queries.New(db.pool).GetKeyStatus(ctx, players.CanonicalKey(key))
	if err != nil {
		return false, false, err
	}
	return status.Active, status.Revoked, nil
}

func (db *Database) CreatePlayerKey(
	ctx context.Context,
	playerId uuid.UUID,
	key ssh.PublicKey,
	label string,
) error {
	return queries.New(db.pool).CreateKey(ctx, queries.CreateKeyParams{
		PlayerID: pgtype.UUID{
			Bytes: [16]byte(playerId),
			Valid: true,
		},
		Key:   players.CanonicalKey(key),
		Label: label,
	})
}
