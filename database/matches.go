package database

import (
	"github.com/ascii-arcade/bookshelf/database/internal/queries"
	"github.com/ascii-arcade/bookshelf/matches"
)

func toMatch(sqlcMatch queries.Match) (*matches.Match, error) {
	id, err := toUUID(sqlcMatch.ID)
	if err != nil {
		return nil, err
	}

	startedAt, err := toTime(sqlcMatch.StartedAt)
	if err != nil {
		return nil, err
	}

	endedAt, err := toTime(sqlcMatch.EndedAt)
	if err != nil {
		return nil, err
	}

	return &matches.Match{
		Id:              id,
		GameId:          sqlcMatch.GameID,
		ExternalMatchId: sqlcMatch.ExternalMatchID,
		GameVersion:     sqlcMatch.GameVersion,
		StartedAt:       *startedAt,
		EndedAt:         endedAt,
		Status:          matches.MatchStatus(sqlcMatch.Status),
		ContentDigest:   sqlcMatch.ContentDigest,
	}, nil
}

func toMatches(sqlcMatches []queries.Match) ([]*matches.Match, error) {
	matchesList := make([]*matches.Match, 0, len(sqlcMatches))
	for _, sqlcMatch := range sqlcMatches {
		match, err := toMatch(sqlcMatch)
		if err != nil {
			return nil, err
		}
		matchesList = append(matchesList, match)
	}
	return matchesList, nil
}
