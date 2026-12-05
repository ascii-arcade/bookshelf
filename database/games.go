package database

import (
	"github.com/ascii-arcade/bookshelf/database/internal/queries"
	"github.com/ascii-arcade/bookshelf/games"
)

func toGame(sqlcGame queries.Game) *games.Game {
	return &games.Game{
		Id:         sqlcGame.ID,
		Name:       sqlcGame.Name,
		Enabled:    sqlcGame.Enabled,
		SshHost:    sqlcGame.SshHost,
		SshPort:    sqlcGame.SshPort,
		SshHostKey: sqlcGame.SshHostKey,
	}
}

func toGames(sqlcGames []queries.Game) []*games.Game {
	var result []*games.Game
	for _, g := range sqlcGames {
		result = append(result, toGame(g))
	}
	return result
}

func (db *Database) GetGames() ([]*games.Game, error) {
	sqlcGames, err := queries.New(db.pool).GetGames(db.ctx)
	if err != nil {
		return nil, err
	}
	return toGames(sqlcGames), nil
}
