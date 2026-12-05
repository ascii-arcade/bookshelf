package database

import (
	"context"
	"time"
	"uuid"

	"charm.land/ssh"
	"github.com/ascii-arcade/bookshelf/database/internal/queries"
	"github.com/ascii-arcade/bookshelf/matches"
	"github.com/ascii-arcade/bookshelf/players"
	"github.com/ascii-arcade/bookshelf/utilities"
	"github.com/jackc/pgx/v5/pgtype"
)

func toPlayer(sqlcPlayer queries.Player) (*players.Player, error) {
	id, err := toUUID(sqlcPlayer.ID)
	if err != nil {
		return nil, err
	}

	registeredAt, err := toTime(sqlcPlayer.RegisteredAt)
	if err != nil {
		return nil, err
	}

	disconnectedAt, err := toTime(sqlcPlayer.DisconnectedAt)
	if err != nil {
		return nil, err
	}

	createdAt, err := toTime(sqlcPlayer.CreatedAt)
	if err != nil {
		return nil, err
	}

	updatedAt, err := toTime(sqlcPlayer.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &players.Player{
		Id:             id,
		Username:       sqlcPlayer.Username,
		Discriminator:  sqlcPlayer.Discriminator,
		RegisteredAt:   registeredAt,
		DisconnectedAt: disconnectedAt,
		CreatedAt:      *createdAt,
		UpdatedAt:      *updatedAt,
	}, nil
}

func (db *Database) CreatePlayer(ctx context.Context, username string) (*players.Player, error) {
	discriminator := utilities.GenerateDiscriminator()

TRY_AGAIN:
	available, err := queries.New(db.pool).UsernameAvailable(ctx, queries.UsernameAvailableParams{
		Username:      username,
		Discriminator: discriminator,
	})
	if err != nil {
		return nil, err
	}
	for !available {
		if !available {
			discriminator = utilities.GenerateDiscriminator()
			goto TRY_AGAIN
		}
	}
	now := time.Now()
	sqlcPlayer, err := queries.New(db.pool).CreatePlayer(ctx, queries.CreatePlayerParams{
		Username:      username,
		Discriminator: discriminator,
		RegisteredAt: pgtype.Timestamptz{
			Time:  now,
			Valid: true,
		},
	})
	if err != nil {
		return nil, err
	}
	return toPlayer(sqlcPlayer)
}

func (db *Database) GetPlayerBySshKey(ctx context.Context, sshKey ssh.PublicKey) (*players.Player, error) {
	sqlcPlayer, err := queries.New(db.pool).GetPlayerBySshKey(ctx, players.CanonicalKey(sshKey))
	if err != nil {
		return nil, err
	}
	return toPlayer(sqlcPlayer)
}

func (db *Database) GetPlayerByHandle(ctx context.Context, username, discriminator string) (*players.Player, error) {
	sqlcPlayer, err := queries.New(db.pool).GetPlayerByHandle(ctx, queries.GetPlayerByHandleParams{
		Username:      username,
		Discriminator: discriminator,
	})
	if err != nil {
		return nil, err
	}
	return toPlayer(sqlcPlayer)
}

func (db *Database) AcquireSessionLease(ctx context.Context, playerId uuid.UUID, authMode AuthMode) (uuid.UUID, error) {
	sessionLease, err := queries.New(db.pool).TryAcquireSessionLease(ctx, queries.TryAcquireSessionLeaseParams{
		PlayerID: pgtype.UUID{
			Bytes: playerId,
			Valid: true,
		},
		AuthMode:  authMode.String(),
		GatewayID: "",
	})
	if err != nil {
		return uuid.Nil(), err
	}

	return uuid.Parse(sessionLease.String())
}

func (db *Database) RenewPlayerSessionLease(ctx context.Context, playerId, sessionId uuid.UUID) error {
	return queries.New(db.pool).RenewSessionLease(ctx, queries.RenewSessionLeaseParams{
		PlayerID: pgtype.UUID{
			Bytes: playerId,
			Valid: true,
		},
		SessionID: pgtype.UUID{
			Bytes: sessionId,
			Valid: true,
		},
	})
}

func (db *Database) GetPlayerByRecoveryCode(ctx context.Context, digest []byte) (*players.Player, error) {
	sqlcPlayer, err := queries.New(db.pool).GetPlayerByRecoveryCode(ctx, digest)
	if err != nil {
		return nil, err
	}
	return toPlayer(sqlcPlayer)
}

func (db *Database) GetPlayerMatchHistory(ctx context.Context, playerId uuid.UUID) ([]*matches.Match, error) {
	sqlcMatches, err := queries.New(db.pool).GetPlayerMatchHistory(ctx, pgtype.UUID{
		Bytes: playerId,
		Valid: true,
	})
	if err != nil {
		return nil, err
	}
	return toMatches(sqlcMatches)
}
