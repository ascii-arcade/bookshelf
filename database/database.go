package database

import (
	"context"
	"errors"
	"os"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	pool *pgxpool.Pool
	ctx  context.Context
}

var connection *Database

func Get(ctx context.Context) (*Database, error) {
	if connection == nil {
		pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_CONN_STRING"))
		if err != nil {
			return nil, err
		}

		connection = &Database{
			pool: pool,
			ctx:  ctx,
		}
	}
	return connection, nil
}

func toUUID(id pgtype.UUID) (uuid.UUID, error) {
	if !id.Valid {
		return uuid.Nil(), errors.New("UUID is null")
	}
	return uuid.UUID(id.Bytes), nil
}

func toTime(t pgtype.Timestamptz) (*time.Time, error) {
	if !t.Valid {
		return nil, nil
	}
	if t.InfinityModifier != pgtype.Finite {
		return nil, errors.New("infinite timestamp")
	}
	return &t.Time, nil
}

func (db *Database) Close() error {
	db.pool.Close()
	return nil
}

func (db *Database) Conn() *pgxpool.Pool {
	return db.pool
}

func (db *Database) Ping() bool {
	return db.pool.Ping(db.ctx) == nil
}

func (db *Database) Context() context.Context {
	return db.ctx
}
